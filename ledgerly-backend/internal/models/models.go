package models

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

// User represents a user in the system
type User struct {
	ID                string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Email             string    `json:"email" gorm:"uniqueIndex;not null"`
	PasswordHash      string    `json:"-" gorm:"not null"`
	Name              string    `json:"name" gorm:"not null"`
	AvatarURL         string    `json:"avatar_url"`
	Locale            string    `json:"locale" gorm:"default:'en'"`
	DefaultCurrency   string    `json:"default_currency" gorm:"default:'USD'"`
	NotificationPrefs string    `json:"notification_prefs" gorm:"type:jsonb"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// Group represents a group of users
type Group struct {
	ID         string     `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Name       string     `json:"name" gorm:"not null"`
	Currency   string     `json:"currency" gorm:"not null;default:'USD'"`
	CreatedBy  string     `json:"created_by" gorm:"type:uuid;not null"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	ArchivedAt *time.Time `json:"archived_at"`
}

// GroupMember represents membership in a group
type GroupMember struct {
	ID      string `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	GroupID string `json:"group_id" gorm:"type:uuid;not null;uniqueIndex:idx_group_user"`
	UserID  string `json:"user_id" gorm:"type:uuid;not null;uniqueIndex:idx_group_user"`
	Role    string `json:"role" gorm:"not null;check:role IN ('admin','member')"`
	Status  string `json:"status" gorm:"not null;check:status IN ('active','pending')"`
	Group   Group  `json:"group" gorm:"foreignKey:GroupID"`
	User    User   `json:"user" gorm:"foreignKey:UserID"`
}

// Expense represents an expense in a group
type Expense struct {
	ID             string         `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	GroupID        string         `json:"group_id" gorm:"type:uuid;not null;index"`
	CreatedBy      string         `json:"created_by" gorm:"type:uuid;not null"`
	Description    string         `json:"description" gorm:"not null"`
	Category       string         `json:"category" gorm:"not null"`
	Currency       string         `json:"currency" gorm:"not null"`
	AmountMinor    int64          `json:"amount_minor" gorm:"not null"`
	ExchangeRate   int64          `json:"exchange_rate" gorm:"not null"` // scaled by 1e6
	Date           time.Time      `json:"date" gorm:"not null"`
	Notes          string         `json:"notes"`
	HasAttachment  bool           `json:"has_attachment" gorm:"default:false"`
	AttachmentKey  string         `json:"attachment_key"`
	IsRecurring    bool           `json:"is_recurring" gorm:"default:false"`
	RecurrenceRule string         `json:"recurrence_rule"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	Version        int            `json:"version" gorm:"default:1"`
	Group          Group          `json:"group" gorm:"foreignKey:GroupID"`
	User           User           `json:"user" gorm:"foreignKey:CreatedBy"`
	Splits         []ExpenseSplit `json:"splits" gorm:"foreignKey:ExpenseID"`
}

// ExpenseSplit represents how an expense is split among users
type ExpenseSplit struct {
	ID         string  `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	ExpenseID  string  `json:"expense_id" gorm:"type:uuid;not null;uniqueIndex:idx_expense_user"`
	UserID     string  `json:"user_id" gorm:"type:uuid;not null;uniqueIndex:idx_expense_user"`
	ShareMinor int64   `json:"share_minor" gorm:"not null"`
	Method     string  `json:"method" gorm:"not null;check:method IN ('equal','percent','shares','itemized')"`
	ItemRef    *string `json:"item_ref"`
	Expense    Expense `json:"expense" gorm:"foreignKey:ExpenseID"`
	User       User    `json:"user" gorm:"foreignKey:UserID"`
}

// Settlement represents a payment settlement
type Settlement struct {
	ID          string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	GroupID     string    `json:"group_id" gorm:"type:uuid;not null;index"`
	PayerID     string    `json:"payer_id" gorm:"type:uuid;not null"`
	PayeeID     string    `json:"payee_id" gorm:"type:uuid;not null"`
	Currency    string    `json:"currency" gorm:"not null"`
	AmountMinor int64     `json:"amount_minor" gorm:"not null"`
	Method      string    `json:"method" gorm:"not null;check:method IN ('cash','app_link')"`
	ExternalRef *string   `json:"external_ref"`
	CreatedAt   time.Time `json:"created_at"`
	Group       Group     `json:"group" gorm:"foreignKey:GroupID"`
	Payer       User      `json:"payer" gorm:"foreignKey:PayerID"`
	Payee       User      `json:"payee" gorm:"foreignKey:PayeeID"`
}

// Balance represents a user's balance in a group
type Balance struct {
	UserID      string `json:"user_id"`
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
}

// ActivityLog represents activity logs
type ActivityLog struct {
	ID        string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	GroupID   *string   `json:"group_id" gorm:"type:uuid;index"`
	UserID    *string   `json:"user_id" gorm:"type:uuid;index"`
	Type      string    `json:"type" gorm:"not null"`
	Payload   string    `json:"payload" gorm:"type:jsonb"`
	CreatedAt time.Time `json:"created_at"`
	Group     *Group    `json:"group" gorm:"foreignKey:GroupID"`
	User      *User     `json:"user" gorm:"foreignKey:UserID"`
}

// FXRate represents foreign exchange rates
type FXRate struct {
	BaseCurrency  string    `json:"base_currency" gorm:"primaryKey;not null"`
	QuoteCurrency string    `json:"quote_currency" gorm:"primaryKey;not null"`
	Date          time.Time `json:"date" gorm:"primaryKey;type:date"`
	RatePrecise   int64     `json:"rate_precise" gorm:"not null"` // scaled by 1e8
}

// Session represents user sessions for refresh tokens
type Session struct {
	ID           string    `json:"id" gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	UserID       string    `json:"user_id" gorm:"type:uuid;not null;index"`
	RefreshToken string    `json:"refresh_token" gorm:"unique;not null"`
	DeviceInfo   string    `json:"device_info" gorm:"type:jsonb"`
	ExpiresAt    time.Time `json:"expires_at" gorm:"not null"`
	CreatedAt    time.Time `json:"created_at"`
	User         User      `json:"user" gorm:"foreignKey:UserID"`
}

// IdempotencyKey represents keys for idempotent requests
type IdempotencyKey struct {
	Key          string    `json:"key" gorm:"primaryKey"`
	Status       string    `json:"status" gorm:"not null;check:status IN ('processing','completed','failed')"`
	ResponseHash string    `json:"response_hash"`
	ExpiresAt    time.Time `json:"expires_at" gorm:"not null"`
	CreatedAt    time.Time `json:"created_at"`
}

// BeforeCreate hooks
func (u *User) BeforeCreate(tx *gorm.DB) error {
	u.Email = strings.ToLower(u.Email)
	return nil
}

func (gm *GroupMember) BeforeCreate(tx *gorm.DB) error {
	if gm.Role == "" {
		gm.Role = "member"
	}
	if gm.Status == "" {
		gm.Status = "active"
	}
	return nil
}
