package expenses

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"ledgerly-backend/internal/config"
	"ledgerly-backend/internal/db"
	"ledgerly-backend/internal/models"
)

// Handler handles expense endpoints
type Handler struct {
	cfg *config.Config
	db  *db.DB
}

// NewHandler creates a new expenses handler
func NewHandler(cfg *config.Config, db *db.DB) *Handler {
	return &Handler{cfg: cfg, db: db}
}

// CreateExpenseRequest represents create expense request
type CreateExpenseRequest struct {
	GroupID        string                      `json:"group_id" binding:"required"`
	Description    string                      `json:"description" binding:"required"`
	Category       string                      `json:"category" binding:"required"`
	Currency       string                      `json:"currency" binding:"required"`
	AmountMinor    int64                       `json:"amount_minor" binding:"required"`
	ExchangeRate   int64                       `json:"exchange_rate" binding:"required"`
	Date           string                      `json:"date" binding:"required"`
	Notes          string                      `json:"notes"`
	Splits         []CreateExpenseSplitRequest `json:"splits" binding:"required"`
	AttachmentKey  string                      `json:"attachment_key"`
	IsRecurring    bool                        `json:"is_recurring"`
	RecurrenceRule string                      `json:"recurrence_rule"`
	IdempotencyKey string                      `json:"idempotency_key" binding:"required"`
}

// CreateExpenseSplitRequest represents split in create request
type CreateExpenseSplitRequest struct {
	UserID     string  `json:"user_id" binding:"required"`
	ShareMinor int64   `json:"share_minor" binding:"required"`
	Method     string  `json:"method" binding:"required"`
	ItemRef    *string `json:"item_ref"`
}

// CreateExpense handles creating a new expense
func (h *Handler) CreateExpense(c *gin.Context) {
	var req CreateExpenseRequest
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
			// Return cached response
			c.JSON(http.StatusConflict, gin.H{"error_code": "EXPENSE_CONFLICT", "message": "Expense already created"})
			return
		}
	} else {
		// Create idempotency key
		existing = models.IdempotencyKey{
			Key:       req.IdempotencyKey,
			Status:    "processing",
			ExpiresAt: time.Now().Add(24 * time.Hour),
		}
		h.db.Create(&existing)
	}

	// Verify group membership
	var member models.GroupMember
	if err := h.db.Where("group_id = ? AND user_id = ?", req.GroupID, currentUser.ID).First(&member).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error_code": "GROUP_ACCESS_DENIED", "message": "Not a member of this group"})
		return
	}

	// Create expense
	expense := models.Expense{
		GroupID:        req.GroupID,
		CreatedBy:      currentUser.ID,
		Description:    req.Description,
		Category:       req.Category,
		Currency:       req.Currency,
		AmountMinor:    req.AmountMinor,
		ExchangeRate:   req.ExchangeRate,
		Date:           parseDate(req.Date),
		Notes:          req.Notes,
		AttachmentKey:  req.AttachmentKey,
		IsRecurring:    req.IsRecurring,
		RecurrenceRule: req.RecurrenceRule,
	}

	if err := h.db.Create(&expense).Error; err != nil {
		existing.Status = "failed"
		h.db.Save(&existing)
		c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to create expense"})
		return
	}

	// Create splits
	for _, splitReq := range req.Splits {
		split := models.ExpenseSplit{
			ExpenseID:  expense.ID,
			UserID:     splitReq.UserID,
			ShareMinor: splitReq.ShareMinor,
			Method:     splitReq.Method,
			ItemRef:    splitReq.ItemRef,
		}
		if err := h.db.Create(&split).Error; err != nil {
			existing.Status = "failed"
			h.db.Save(&existing)
			c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to create expense splits"})
			return
		}
	}

	// Mark idempotency as completed
	existing.Status = "completed"
	existing.ResponseHash = "created" // simplified
	h.db.Save(&existing)

	c.JSON(http.StatusCreated, expense)
}

// ListExpenses handles listing expenses for a group
func (h *Handler) ListExpenses(c *gin.Context) {
	groupID := c.Param("groupId")
	cursor := c.Query("cursor")
	limitStr := c.Query("limit")
	limit := 50 // default
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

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

	query := h.db.Where("group_id = ?", groupID).Preload("Splits").Preload("User").Order("created_at DESC")
	if cursor != "" {
		query = query.Where("id < ?", cursor)
	}

	var expenses []models.Expense
	if err := query.Limit(limit).Find(&expenses).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to fetch expenses"})
		return
	}

	hasMore := len(expenses) == limit
	nextCursor := ""
	if hasMore && len(expenses) > 0 {
		nextCursor = expenses[len(expenses)-1].ID
	}

	c.JSON(http.StatusOK, gin.H{
		"data":     expenses,
		"cursor":   nextCursor,
		"has_more": hasMore,
	})
}

// GetExpense handles getting a single expense
func (h *Handler) GetExpense(c *gin.Context) {
	id := c.Param("id")

	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error_code": "AUTH_INVALID", "message": "User not authenticated"})
		return
	}
	currentUser := user.(*models.User)

	var expense models.Expense
	if err := h.db.Preload("Splits").Preload("User").Preload("Group").Where("id = ?", id).First(&expense).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error_code": "EXPENSE_NOT_FOUND", "message": "Expense not found"})
		return
	}

	// Verify membership
	var member models.GroupMember
	if err := h.db.Where("group_id = ? AND user_id = ?", expense.GroupID, currentUser.ID).First(&member).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error_code": "GROUP_ACCESS_DENIED", "message": "Not a member of this group"})
		return
	}

	c.JSON(http.StatusOK, expense)
}

// UpdateExpense handles updating an expense
func (h *Handler) UpdateExpense(c *gin.Context) {
	id := c.Param("id")
	var req CreateExpenseRequest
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

	var expense models.Expense
	if err := h.db.Where("id = ?", id).First(&expense).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error_code": "EXPENSE_NOT_FOUND", "message": "Expense not found"})
		return
	}

	// Only creator can update
	if expense.CreatedBy != currentUser.ID {
		c.JSON(http.StatusForbidden, gin.H{"error_code": "AUTH_FORBIDDEN", "message": "Only expense creator can update"})
		return
	}

	// Update expense
	expense.Description = req.Description
	expense.Category = req.Category
	expense.Currency = req.Currency
	expense.AmountMinor = req.AmountMinor
	expense.ExchangeRate = req.ExchangeRate
	expense.Date = parseDate(req.Date)
	expense.Notes = req.Notes
	expense.AttachmentKey = req.AttachmentKey
	expense.IsRecurring = req.IsRecurring
	expense.RecurrenceRule = req.RecurrenceRule
	expense.Version++

	if err := h.db.Save(&expense).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to update expense"})
		return
	}

	// Update splits - delete old and create new
	if err := h.db.Where("expense_id = ?", id).Delete(&models.ExpenseSplit{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to update splits"})
		return
	}

	for _, splitReq := range req.Splits {
		split := models.ExpenseSplit{
			ExpenseID:  expense.ID,
			UserID:     splitReq.UserID,
			ShareMinor: splitReq.ShareMinor,
			Method:     splitReq.Method,
			ItemRef:    splitReq.ItemRef,
		}
		if err := h.db.Create(&split).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to update splits"})
			return
		}
	}

	c.JSON(http.StatusOK, expense)
}

// DeleteExpense handles deleting an expense
func (h *Handler) DeleteExpense(c *gin.Context) {
	id := c.Param("id")

	user, exists := c.Get("user")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error_code": "AUTH_INVALID", "message": "User not authenticated"})
		return
	}
	currentUser := user.(*models.User)

	var expense models.Expense
	if err := h.db.Where("id = ?", id).First(&expense).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error_code": "EXPENSE_NOT_FOUND", "message": "Expense not found"})
		return
	}

	// Only creator can delete
	if expense.CreatedBy != currentUser.ID {
		c.JSON(http.StatusForbidden, gin.H{"error_code": "AUTH_FORBIDDEN", "message": "Only expense creator can delete"})
		return
	}

	if err := h.db.Delete(&expense).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error_code": "INTERNAL_ERROR", "message": "Failed to delete expense"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Expense deleted"})
}

func parseDate(dateStr string) time.Time {
	if t, err := time.Parse("2006-01-02", dateStr); err == nil {
		return t
	}
	return time.Now()
}
