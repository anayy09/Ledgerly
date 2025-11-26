package config

import (
	"time"

	"github.com/caarlos0/env/v10"
)

// Config holds all configuration for the application
type Config struct {
	// Server
	Port         string   `env:"PORT" envDefault:"8080"`
	Host         string   `env:"HOST" envDefault:"0.0.0.0"`
	Env          string   `env:"ENV" envDefault:"development"`
	FrontendURL  string   `env:"FRONTEND_URL" envDefault:"http://localhost:3000"`
	CORSOrigins  []string `env:"CORS_ORIGINS" envSeparator:","`
	CookieDomain string   `env:"COOKIE_DOMAIN" envDefault:""`

	// Database
	DBHost     string `env:"DB_HOST" envDefault:"localhost"`
	DBPort     string `env:"DB_PORT" envDefault:"5432"`
	DBUser     string `env:"DB_USER" envDefault:"ledgerly"`
	DBPassword string `env:"DB_PASSWORD" envDefault:"password"`
	DBName     string `env:"DB_NAME" envDefault:"ledgerly"`
	DBSSLMode  string `env:"DB_SSL_MODE" envDefault:"disable"`

	// Auth
	JWTSecret         string        `env:"JWT_SECRET,required"`
	RefreshSecret     string        `env:"REFRESH_SECRET,required"`
	JWTExpiry         time.Duration `env:"JWT_EXPIRY" envDefault:"15m"`
	RefreshExpiry     time.Duration `env:"REFRESH_EXPIRY" envDefault:"168h"`
	BcryptCost        int           `env:"BCRYPT_COST" envDefault:"12"`
	ResetTokenExpiry  time.Duration `env:"RESET_TOKEN_EXPIRY" envDefault:"1h"`
	VerifyTokenExpiry time.Duration `env:"VERIFY_TOKEN_EXPIRY" envDefault:"24h"`

	// SMTP
	SMTPHost     string `env:"SMTP_HOST"`
	SMTPPort     string `env:"SMTP_PORT" envDefault:"587"`
	SMTPUser     string `env:"SMTP_USER"`
	SMTPPassword string `env:"SMTP_PASSWORD"`
	SMTPFrom     string `env:"SMTP_FROM"`

	// Features
	EnableCSRF          bool `env:"ENABLE_CSRF" envDefault:"true"`
	EnableRecurring     bool `env:"ENABLE_RECURRING" envDefault:"true"`
	EnableAttachments   bool `env:"ENABLE_ATTACHMENTS" envDefault:"false"`
	EnableNotifications bool `env:"ENABLE_NOTIFICATIONS" envDefault:"true"`

	// Storage (for attachments)
	S3Endpoint  string `env:"S3_ENDPOINT"`
	S3Bucket    string `env:"S3_BUCKET"`
	S3AccessKey string `env:"S3_ACCESS_KEY"`
	S3SecretKey string `env:"S3_SECRET_KEY"`
	S3Region    string `env:"S3_REGION" envDefault:"us-east-1"`
	S3Secure    bool   `env:"S3_SECURE" envDefault:"true"`

	// Rate Limiting
	RateLimitIP     int           `env:"RATE_LIMIT_IP" envDefault:"100"`
	RateLimitUser   int           `env:"RATE_LIMIT_USER" envDefault:"500"`
	RateLimitWindow time.Duration `env:"RATE_LIMIT_WINDOW" envDefault:"1m"`

	// Observability
	OtelServiceName  string `env:"OTEL_SERVICE_NAME" envDefault:"ledgerly-backend"`
	OtelExporterOTLP string `env:"OTEL_EXPORTER_OTLP"`
	PrometheusPath   string `env:"PROMETHEUS_PATH" envDefault:"/metrics"`

	// FX
	FXAPIKey string `env:"FX_API_KEY"`
}

// Load loads the configuration from environment variables
func Load() (*Config, error) {
	cfg := &Config{}
	if err := env.Parse(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
