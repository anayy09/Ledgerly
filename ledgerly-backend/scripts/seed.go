package main

import (
	"log"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"ledgerly-backend/internal/config"
	"ledgerly-backend/internal/db"
	"ledgerly-backend/internal/models"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	database, err := db.New(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Create test users
	users := []models.User{
		{
			ID:           uuid.New().String(),
			Email:        "alice@example.com",
			PasswordHash: hashPassword("password123"),
			Name:         "Alice Johnson",
			Locale:       "en",
			DefaultCurrency: "USD",
		},
		{
			ID:           uuid.New().String(),
			Email:        "bob@example.com",
			PasswordHash: hashPassword("password123"),
			Name:         "Bob Smith",
			Locale:       "en",
			DefaultCurrency: "USD",
		},
		{
			ID:           uuid.New().String(),
			Email:        "charlie@example.com",
			PasswordHash: hashPassword("password123"),
			Name:         "Charlie Brown",
			Locale:       "en",
			DefaultCurrency: "USD",
		},
	}

	for _, user := range users {
		if err := database.Create(&user).Error; err != nil {
			log.Printf("Failed to create user %s: %v", user.Email, err)
		}
	}

	// Create test group
	group := models.Group{
		ID:       uuid.New().String(),
		Name:     "Weekend Trip",
		Currency: "USD",
		CreatedBy: users[0].ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := database.Create(&group).Error; err != nil {
		log.Fatalf("Failed to create group: %v", err)
	}

	// Add members
	members := []models.GroupMember{
		{GroupID: group.ID, UserID: users[0].ID, Role: "admin", Status: "active"},
		{GroupID: group.ID, UserID: users[1].ID, Role: "member", Status: "active"},
		{GroupID: group.ID, UserID: users[2].ID, Role: "member", Status: "active"},
	}

	for _, member := range members {
		if err := database.Create(&member).Error; err != nil {
			log.Printf("Failed to create member: %v", err)
		}
	}

	// Create test expense
	expense := models.Expense{
		ID:          uuid.New().String(),
		GroupID:     group.ID,
		CreatedBy:   users[0].ID,
		Description: "Hotel booking",
		Category:    "Accommodation",
		Currency:    "USD",
		AmountMinor: 20000, // $200.00
		ExchangeRate: 1000000, // 1:1 for same currency
		Date:        time.Now().AddDate(0, 0, -1),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		Version:     1,
	}

	if err := database.Create(&expense).Error; err != nil {
		log.Fatalf("Failed to create expense: %v", err)
	}

	// Create expense splits
	splits := []models.ExpenseSplit{
		{ExpenseID: expense.ID, UserID: users[0].ID, ShareMinor: 6667, Method: "equal"},
		{ExpenseID: expense.ID, UserID: users[1].ID, ShareMinor: 6667, Method: "equal"},
		{ExpenseID: expense.ID, UserID: users[2].ID, ShareMinor: 6666, Method: "equal"},
	}

	for _, split := range splits {
		if err := database.Create(&split).Error; err != nil {
			log.Printf("Failed to create split: %v", err)
		}
	}

	log.Println("Database seeded successfully!")
}

func hashPassword(password string) string {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(hash)
}