package balances

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ledgerly-backend/internal/config"
	"ledgerly-backend/internal/db"
	"ledgerly-backend/internal/models"
)

// Handler handles balance endpoints
type Handler struct {
	cfg *config.Config
	db  *db.DB
}

// NewHandler creates a new balances handler
func NewHandler(cfg *config.Config, db *db.DB) *Handler {
	return &Handler{cfg: cfg, db: db}
}

// GetBalances handles getting balances for a group
func (h *Handler) GetBalances(c *gin.Context) {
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

	// Get group currency
	var group models.Group
	if err := h.db.Where("id = ?", groupID).First(&group).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error_code": "GROUP_NOT_FOUND", "message": "Group not found"})
		return
	}

	// Calculate balances
	// This is a simplified calculation - in production, you'd use proper accounting logic
	type BalanceResult struct {
		UserID      string
		AmountMinor int64
	}

	var balances []BalanceResult
	query := `
		SELECT
			COALESCE(es.user_id, gm.user_id) as user_id,
			COALESCE(SUM(es.share_minor), 0) - COALESCE(SUM(e.amount_minor * e.exchange_rate / 1000000), 0) as amount_minor
		FROM group_members gm
		LEFT JOIN expense_splits es ON es.user_id = gm.user_id AND es.expense_id IN (
			SELECT id FROM expenses WHERE group_id = ?
		)
		LEFT JOIN expenses e ON e.id = es.expense_id AND e.created_by = gm.user_id
		WHERE gm.group_id = ?
		GROUP BY gm.user_id
	`
	if err := h.db.Raw(query, groupID, groupID).Scan(&balances).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to calculate balances"})
		return
	}

	// Convert to response format
	var response []models.Balance
	for _, b := range balances {
		response = append(response, models.Balance{
			UserID:      b.UserID,
			AmountMinor: b.AmountMinor,
			Currency:    group.Currency,
		})
	}

	c.JSON(http.StatusOK, response)
}
