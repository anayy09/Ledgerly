package auth

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ledgerly-backend/internal/config"
	"ledgerly-backend/internal/db"
	"ledgerly-backend/internal/models"
)

// Handler handles auth endpoints
type Handler struct {
	cfg *config.Config
	db  *db.DB
}

// NewHandler creates a new auth handler
func NewHandler(cfg *config.Config, db *db.DB) *Handler {
	return &Handler{cfg: cfg, db: db}
}

// generateCSRFToken generates a random CSRF token
func generateCSRFToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// RegisterRequest represents register request
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Name     string `json:"name" binding:"required"`
}

// Register handles user registration
func (h *Handler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request", "details": err.Error()})
		return
	}

	// Check if user exists
	var existing models.User
	if err := h.db.Where("email = ?", strings.ToLower(req.Email)).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "User already exists"})
		return
	}

	// Hash password
	hash, err := HashPassword(req.Password, h.cfg.BcryptCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	// Create user
	user := models.User{
		ID:                uuid.New().String(),
		Email:             strings.ToLower(req.Email),
		PasswordHash:      hash,
		Name:              req.Name,
		NotificationPrefs: "{}",
	}

	if err := h.db.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully"})
}

// LoginRequest represents login request
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse represents login response
type LoginResponse struct {
	Message string `json:"message"`
}

// Login handles user login
func (h *Handler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error_code": "VALIDATION_ERROR", "message": "Invalid request", "details": err.Error()})
		return
	}

	// Find user
	var user models.User
	if err := h.db.Where("email = ?", strings.ToLower(req.Email)).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error_code": "AUTH_INVALID", "message": "Invalid credentials"})
		return
	}

	// Check password
	if !CheckPassword(req.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error_code": "AUTH_INVALID", "message": "Invalid credentials"})
		return
	}

	// Generate tokens
	accessToken, err := GenerateToken(user.ID, user.Email, h.cfg.JWTSecret, h.cfg.JWTExpiry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to generate access token"})
		return
	}

	refreshToken, err := GenerateToken(user.ID, user.Email, h.cfg.RefreshSecret, h.cfg.RefreshExpiry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to generate refresh token"})
		return
	}

	// Store refresh token in session
	session := models.Session{
		UserID:       user.ID,
		RefreshToken: refreshToken,
		DeviceInfo:   "{}",
		ExpiresAt:    time.Now().Add(h.cfg.RefreshExpiry),
	}
	if err := h.db.Create(&session).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to create session"})
		return
	}

	// Generate CSRF token
	csrfToken, err := generateCSRFToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to generate CSRF token"})
		return
	}

	// Set cookies
	sameSite := http.SameSiteLaxMode
	if h.cfg.Env == "production" {
		sameSite = http.SameSiteStrictMode
	}
	c.SetSameSite(sameSite)
	c.SetCookie("access_token", accessToken, int(h.cfg.JWTExpiry.Seconds()), "/", h.cfg.CookieDomain, true, true)
	c.SetCookie("refresh_token", refreshToken, int(h.cfg.RefreshExpiry.Seconds()), "/", h.cfg.CookieDomain, true, true)
	c.SetCookie("csrf_token", csrfToken, int(h.cfg.JWTExpiry.Seconds()), "/", h.cfg.CookieDomain, false, false) // not httpOnly for JS access

	c.JSON(http.StatusOK, LoginResponse{
		Message: "Login successful",
	})
}

// Refresh handles token refresh
func (h *Handler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Refresh token required"})
		return
	}

	claims, err := ValidateToken(refreshToken, h.cfg.RefreshSecret)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid refresh token"})
		return
	}

	// Check session
	var session models.Session
	if err := h.db.Where("refresh_token = ?", refreshToken).First(&session).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Session not found"})
		return
	}

	if time.Now().After(session.ExpiresAt) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Refresh token expired"})
		return
	}

	// Generate new tokens
	accessToken, err := GenerateToken(claims.UserID, claims.Email, h.cfg.JWTSecret, h.cfg.JWTExpiry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate access token"})
		return
	}

	newRefreshToken, err := GenerateToken(claims.UserID, claims.Email, h.cfg.RefreshSecret, h.cfg.RefreshExpiry)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate refresh token"})
		return
	}

	// Update session
	session.RefreshToken = newRefreshToken
	session.ExpiresAt = time.Now().Add(h.cfg.RefreshExpiry)
	if err := h.db.Save(&session).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to update session"})
		return
	}

	// Generate new CSRF token
	csrfToken, err := generateCSRFToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to generate CSRF token"})
		return
	}

	// Set new cookies
	sameSite := http.SameSiteLaxMode
	if h.cfg.Env == "production" {
		sameSite = http.SameSiteStrictMode
	}
	c.SetSameSite(sameSite)
	c.SetCookie("access_token", accessToken, int(h.cfg.JWTExpiry.Seconds()), "/", h.cfg.CookieDomain, true, true)
	c.SetCookie("refresh_token", newRefreshToken, int(h.cfg.RefreshExpiry.Seconds()), "/", h.cfg.CookieDomain, true, true)
	c.SetCookie("csrf_token", csrfToken, int(h.cfg.JWTExpiry.Seconds()), "/", h.cfg.CookieDomain, false, false)

	c.JSON(http.StatusOK, LoginResponse{
		Message: "Tokens refreshed",
	})
}

// Logout handles logout
func (h *Handler) Logout(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "Logged out"})
		return
	}

	// Delete session
	if err := h.db.Where("refresh_token = ?", refreshToken).Delete(&models.Session{}).Error; err != nil {
		// Log error but don't fail
	}

	// Clear cookies
	c.SetCookie("access_token", "", -1, "/", "", true, true)
	c.SetCookie("refresh_token", "", -1, "/", "", true, true)

	c.JSON(http.StatusOK, gin.H{"message": "Logged out"})
}

// ForgotPassword handles forgot password
func (h *Handler) ForgotPassword(c *gin.Context) {
	// Placeholder - implement email sending
	c.JSON(http.StatusOK, gin.H{"message": "Password reset email sent"})
}

// ResetPassword handles password reset
func (h *Handler) ResetPassword(c *gin.Context) {
	// Placeholder
	c.JSON(http.StatusOK, gin.H{"message": "Password reset successfully"})
}

// Me returns current user info
func (h *Handler) Me(c *gin.Context) {
	user, exists := GetUserFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":               user.ID,
		"email":            user.Email,
		"name":             user.Name,
		"avatar_url":       user.AvatarURL,
		"locale":           user.Locale,
		"default_currency": user.DefaultCurrency,
	})
}
