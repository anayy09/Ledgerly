package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/didip/tollbooth/v7"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"ledgerly-backend/internal/auth"
	"ledgerly-backend/internal/balances"
	"ledgerly-backend/internal/config"
	"ledgerly-backend/internal/db"
	"ledgerly-backend/internal/expenses"
	"ledgerly-backend/internal/groups"
	"ledgerly-backend/internal/logging"
	"ledgerly-backend/internal/metrics"
	"ledgerly-backend/internal/models"
	"ledgerly-backend/internal/settlements"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logging
	logging.InitLogger(cfg.Env)

	// Initialize metrics
	metrics.Init()

	// Connect to database
	database, err := db.New(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Auto-migrate (for development; in production use migrations)
	if cfg.Env == "development" {
		if err := database.AutoMigrate(&models.User{}, &models.Group{}, &models.GroupMember{}, &models.Expense{}, &models.ExpenseSplit{}, &models.Settlement{}, &models.ActivityLog{}, &models.FXRate{}, &models.Session{}, &models.IdempotencyKey{}); err != nil {
			log.Fatalf("Failed to migrate database: %v", err)
		}
	}

	// Setup Gin
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// Middleware
	r.Use(gin.Recovery())
	r.Use(logging.GinMiddleware())
	r.Use(metrics.GinMiddleware())

	// CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.FrontendURL},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-CSRF-Token"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Security headers
	// TODO: Implement secure headers
	// secureMiddleware := secure.New(secure.Options{
	// 	FrameDeny:             true,
	// 	ContentTypeNosniff:    true,
	// 	BrowserXssFilter:      true,
	// 	ContentSecurityPolicy: "default-src 'self'",
	// 	HSTSMaxAge:            31536000,
	// })
	// r.Use(gin.WrapH(secureMiddleware.Handler()))

	// Rate limiting
	lmt := tollbooth.NewLimiter(float64(cfg.RateLimitIP)/60.0, nil) // requests per second
	lmt.SetIPLookups([]string{"X-Real-IP", "X-Forwarded-For", "RemoteAddr"})
	r.Use(func(c *gin.Context) {
		httpError := tollbooth.LimitByRequest(lmt, c.Writer, c.Request)
		if httpError != nil {
			c.Data(httpError.StatusCode, lmt.GetMessageContentType(), []byte(httpError.Message))
			c.Abort()
			return
		}
		c.Next()
	})

	// CSRF if enabled
	if cfg.EnableCSRF {
		r.Use(csrfMiddleware(cfg))
	} // Routes
	setupRoutes(r, cfg, database)

	// Metrics endpoint
	r.GET(cfg.PrometheusPath, metrics.Handler())

	// Start server
	srv := &http.Server{
		Addr:    cfg.Host + ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		log.Printf("Starting server on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func setupRoutes(r *gin.Engine, cfg *config.Config, database *db.DB) {
	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1
	v1 := r.Group("/v1")
	{
		// Auth routes
		authGroup := v1.Group("/auth")
		{
			authHandler := auth.NewHandler(cfg, database)
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
			authGroup.POST("/refresh", authHandler.Refresh)
			authGroup.POST("/logout", authHandler.Logout)
			authGroup.POST("/forgot", authHandler.ForgotPassword)
			authGroup.POST("/reset", authHandler.ResetPassword)
			authGroup.GET("/me", auth.AuthMiddleware(cfg, database), authHandler.Me)
		}

		// Groups routes
		groupsGroup := v1.Group("/groups")
		groupsGroup.Use(auth.AuthMiddleware(cfg, database))
		{
			groupsHandler := groups.NewHandler(database)
			groupsGroup.POST("", groupsHandler.CreateGroup)
			groupsGroup.GET("", groupsHandler.ListGroups)
			groupsGroup.GET("/:id", groupsHandler.GetGroup)
			groupsGroup.PATCH("/:id", groupsHandler.UpdateGroup)
			groupsGroup.DELETE("/:id", groupsHandler.DeleteGroup)
			groupsGroup.POST("/:id/members", groupsHandler.AddMember)
			groupsGroup.DELETE("/:id/members/:userId", groupsHandler.RemoveMember)
		}

		// Expenses routes
		expensesHandler := expenses.NewHandler(cfg, database)
		expensesGroup := v1.Group("/expenses")
		expensesGroup.Use(auth.AuthMiddleware(cfg, database))
		{
			expensesGroup.POST("", expensesHandler.CreateExpense)
			expensesGroup.GET("/:id", expensesHandler.GetExpense)
			expensesGroup.PUT("/:id", expensesHandler.UpdateExpense)
			expensesGroup.DELETE("/:id", expensesHandler.DeleteExpense)
		}

		// Group expenses
		groupsGroup.GET("/:id/expenses", auth.AuthMiddleware(cfg, database), expensesHandler.ListExpenses)
		groupsGroup.GET("/:id/balances", auth.AuthMiddleware(cfg, database), balances.NewHandler(cfg, database).GetBalances)
		groupsGroup.POST("/:id/settlements", auth.AuthMiddleware(cfg, database), settlements.NewHandler(cfg, database).CreateSettlement)
		groupsGroup.GET("/:id/settlements", auth.AuthMiddleware(cfg, database), settlements.NewHandler(cfg, database).ListSettlements)
		groupsGroup.GET("/:id/settlements/suggest", auth.AuthMiddleware(cfg, database), settlements.NewHandler(cfg, database).SuggestSettlements)
	}
}

// Placeholder middleware functions - implement in separate files
func csrfMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip CSRF for auth POST/PUT/PATCH/DELETE, but set token for GET
		if strings.HasPrefix(c.Request.URL.Path, "/v1/auth") && c.Request.Method != "GET" {
			c.Next()
			return
		}
		// For GET, set CSRF token
		if c.Request.Method == "GET" {
			token := generateToken()
			c.SetCookie("csrf_token", token, 3600, "/", "localhost", false, false)
		} else if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" || c.Request.Method == "DELETE" {
			csrfToken, err := c.Cookie("csrf_token")
			if err != nil {
				c.JSON(http.StatusForbidden, gin.H{"error_code": "AUTH_FORBIDDEN", "message": "CSRF token required"})
				c.Abort()
				return
			}
			headerToken := c.GetHeader("X-CSRF-Token")
			if csrfToken != headerToken {
				c.JSON(http.StatusForbidden, gin.H{"error_code": "AUTH_FORBIDDEN", "message": "CSRF token mismatch"})
				c.Abort()
				return
			}
		}
		c.Next()
	}
}

func generateToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}
