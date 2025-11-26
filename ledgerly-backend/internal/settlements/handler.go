package settlements

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"ledgerly-backend/internal/config"
	"ledgerly-backend/internal/db"
	"ledgerly-backend/internal/models"
)

// Handler handles settlement endpoints
type Handler struct {
	cfg *config.Config
	db  *db.DB
}

// NewHandler creates a new settlements handler
func NewHandler(cfg *config.Config, db *db.DB) *Handler {
	return &Handler{cfg: cfg, db: db}
}

// CreateSettlementRequest represents create settlement request
type CreateSettlementRequest struct {
	PayerID        string  `json:"payer_id" binding:"required"`
	PayeeID        string  `json:"payee_id" binding:"required"`
	Currency       string  `json:"currency" binding:"required"`
	AmountMinor    int64   `json:"amount_minor" binding:"required"`
	Method         string  `json:"method" binding:"required"`
	ExternalRef    *string `json:"external_ref"`
	IdempotencyKey string  `json:"idempotency_key" binding:"required"`
}

// CreateSettlement handles creating a new settlement
func (h *Handler) CreateSettlement(c *gin.Context) {
	groupID := c.Param("id")
	var req CreateSettlementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error_code": "VALIDATION_ERROR", "message": "Invalid request", "details": err.Error()})
		return
	}

	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error_code": "AUTH_INVALID", "message": "User not authenticated"})
		return
	}
	currentUser := user.(*models.User)

	// Check idempotency
	var existing models.IdempotencyKey
	if err := h.db.Where("key = ?", req.IdempotencyKey).First(&existing).Error; err == nil {
		if existing.Status == "completed" {
			c.JSON(http.StatusConflict, gin.H{"error_code": "EXPENSE_CONFLICT", "message": "Settlement already created"})
			return
		}
	} else {
		existing = models.IdempotencyKey{
			Key:       req.IdempotencyKey,
			Status:    "processing",
			ExpiresAt: time.Now().Add(24 * time.Hour),
		}
		h.db.Create(&existing)
	}

	// Verify group membership for both users
	var payerMember, payeeMember models.GroupMember
	if err := h.db.Where("group_id = ? AND user_id = ?", groupID, req.PayerID).First(&payerMember).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error_code": "GROUP_ACCESS_DENIED", "message": "Payer not in group"})
		return
	}
	if err := h.db.Where("group_id = ? AND user_id = ?", groupID, req.PayeeID).First(&payeeMember).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error_code": "GROUP_ACCESS_DENIED", "message": "Payee not in group"})
		return
	}

	// Only allow if current user is payer or payee
	if currentUser.ID != req.PayerID && currentUser.ID != req.PayeeID {
		c.JSON(http.StatusForbidden, gin.H{"error_code": "AUTH_FORBIDDEN", "message": "Can only create settlements involving yourself"})
		return
	}

	// Create settlement
	settlement := models.Settlement{
		GroupID:     groupID,
		PayerID:     req.PayerID,
		PayeeID:     req.PayeeID,
		Currency:    req.Currency,
		AmountMinor: req.AmountMinor,
		Method:      req.Method,
		ExternalRef: req.ExternalRef,
	}

	if err := h.db.Create(&settlement).Error; err != nil {
		existing.Status = "failed"
		h.db.Save(&existing)
		c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to create settlement"})
		return
	}

	// Mark idempotency as completed
	existing.Status = "completed"
	h.db.Save(&existing)

	c.JSON(http.StatusCreated, settlement)
}

// ListSettlements handles listing settlements for a group
func (h *Handler) ListSettlements(c *gin.Context) {
	groupID := c.Param("id")

	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error_code": "AUTH_INVALID", "message": "User not authenticated"})
		return
	}
	currentUser := user.(*models.User)

	// Verify membership
	var member models.GroupMember
	if err := h.db.Where("group_id = ? AND user_id = ?", groupID, currentUser.ID).First(&member).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error_code": "GROUP_ACCESS_DENIED", "message": "Not a member of this group"})
		return
	}

	var settlements []models.Settlement
	if err := h.db.Where("group_id = ?", groupID).Preload("Payer").Preload("Payee").Order("created_at DESC").Find(&settlements).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to fetch settlements"})
		return
	}

	c.JSON(http.StatusOK, settlements)
}

// SuggestSettlements handles suggesting settlements to simplify debt
func (h *Handler) SuggestSettlements(c *gin.Context) {
	groupID := c.Param("id")

	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error_code": "AUTH_INVALID", "message": "User not authenticated"})
		return
	}
	currentUser := user.(*models.User)

	// Verify membership
	var member models.GroupMember
	if err := h.db.Where("group_id = ? AND user_id = ?", groupID, currentUser.ID).First(&member).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error_code": "GROUP_ACCESS_DENIED", "message": "Not a member of this group"})
		return
	}

	// Placeholder: return empty suggestions
	suggestions := []CreateSettlementRequest{}
	c.JSON(http.StatusOK, suggestions)
}
