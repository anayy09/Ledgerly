package groups

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"ledgerly-backend/internal/auth"
	"ledgerly-backend/internal/db"
	"ledgerly-backend/internal/models"
)

// Handler handles group endpoints
type Handler struct {
	db *db.DB
}

// NewHandler creates a new groups handler
func NewHandler(db *db.DB) *Handler {
	return &Handler{db: db}
}

// CreateGroupRequest represents create group request
type CreateGroupRequest struct {
	Name     string `json:"name" binding:"required"`
	Currency string `json:"currency" binding:"required,len=3"`
}

// CreateGroup handles group creation
func (h *Handler) CreateGroup(c *gin.Context) {
	user, exists := auth.GetUserFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req CreateGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request", "details": err.Error()})
		return
	}

	group := models.Group{
		ID:       uuid.New().String(),
		Name:     req.Name,
		Currency: req.Currency,
		CreatedBy: user.ID,
	}

	if err := h.db.Create(&group).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create group"})
		return
	}

	// Add creator as admin member
	member := models.GroupMember{
		GroupID: group.ID,
		UserID:  user.ID,
		Role:    "admin",
		Status:  "active",
	}

	if err := h.db.Create(&member).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add member"})
		return
	}

	c.JSON(http.StatusCreated, group)
}

// ListGroups handles listing user's groups
func (h *Handler) ListGroups(c *gin.Context) {
	user, exists := auth.GetUserFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var groups []models.Group
	if err := h.db.Joins("JOIN group_members gm ON gm.group_id = groups.id").
		Where("gm.user_id = ? AND gm.status = 'active'", user.ID).
		Find(&groups).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch groups"})
		return
	}

	c.JSON(http.StatusOK, groups)
}

// GetGroup handles getting group details
func (h *Handler) GetGroup(c *gin.Context) {
	user, exists := auth.GetUserFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	groupID := c.Param("id")
	if groupID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Group ID required"})
		return
	}

	var group models.Group
	if err := h.db.Where("id = ?", groupID).First(&group).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Group not found"})
		return
	}

	// Check if user is member
	var member models.GroupMember
	if err := h.db.Where("group_id = ? AND user_id = ? AND status = 'active'", groupID, user.ID).First(&member).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
		return
	}

	c.JSON(http.StatusOK, group)
}

// UpdateGroup handles group updates
func (h *Handler) UpdateGroup(c *gin.Context) {
	user, exists := auth.GetUserFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	groupID := c.Param("id")
	var req CreateGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request", "details": err.Error()})
		return
	}

	// Check permissions
	var member models.GroupMember
	if err := h.db.Where("group_id = ? AND user_id = ? AND role = 'admin' AND status = 'active'", groupID, user.ID).First(&member).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
		return
	}

	if err := h.db.Model(&models.Group{}).Where("id = ?", groupID).Updates(map[string]interface{}{
		"name": req.Name,
		"currency": req.Currency,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update group"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Group updated"})
}

// DeleteGroup handles group deletion (archive)
func (h *Handler) DeleteGroup(c *gin.Context) {
	user, exists := auth.GetUserFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	groupID := c.Param("id")

	// Check permissions
	var member models.GroupMember
	if err := h.db.Where("group_id = ? AND user_id = ? AND role = 'admin' AND status = 'active'", groupID, user.ID).First(&member).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
		return
	}

	if err := h.db.Model(&models.Group{}).Where("id = ?", groupID).Update("archived_at", "NOW()").Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to archive group"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Group archived"})
}

// AddMember handles adding a member to group
func (h *Handler) AddMember(c *gin.Context) {
	user, exists := auth.GetUserFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	groupID := c.Param("id")
	userEmail := c.Query("email")
	if userEmail == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User email required"})
		return
	}

	// Check permissions
	var member models.GroupMember
	if err := h.db.Where("group_id = ? AND user_id = ? AND role = 'admin' AND status = 'active'", groupID, user.ID).First(&member).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
		return
	}

	// Find user by email
	var invitee models.User
	if err := h.db.Where("email = ?", userEmail).First(&invitee).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Check if already member
	if err := h.db.Where("group_id = ? AND user_id = ?", groupID, invitee.ID).First(&member).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "User already in group"})
		return
	}

	// Add as pending member
	newMember := models.GroupMember{
		GroupID: groupID,
		UserID:  invitee.ID,
		Role:    "member",
		Status:  "pending",
	}

	if err := h.db.Create(&newMember).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add member"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Member added"})
}

// RemoveMember handles removing a member
func (h *Handler) RemoveMember(c *gin.Context) {
	user, exists := auth.GetUserFromContext(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	groupID := c.Param("id")
	userID := c.Param("userId")

	// Check permissions (admin or self)
	var isAdmin bool
	if err := h.db.Where("group_id = ? AND user_id = ? AND role = 'admin' AND status = 'active'", groupID, user.ID).First(&models.GroupMember{}).Error; err == nil {
		isAdmin = true
	}

	if !isAdmin && user.ID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Permission denied"})
		return
	}

	if err := h.db.Where("group_id = ? AND user_id = ?", groupID, userID).Delete(&models.GroupMember{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove member"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Member removed"})
}