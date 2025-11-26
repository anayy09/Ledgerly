# Ledgerly Backend

A production-ready REST API for expense tracking and splitting, built with Go, Gin, GORM, and PostgreSQL.

## Features

- **Authentication**: JWT-based auth with secure cookies, refresh tokens, and session management
- **Groups & Members**: Create groups and manage memberships
- **Expenses**: Track expenses with advanced splitting (equal, percent, shares, itemized)
- **Balances**: Real-time balance calculations with debt simplification
- **Settlements**: Record payments and settlements
- **Recurring Expenses**: Automated recurring expense creation
- **FX Rates**: Multi-currency support with exchange rate handling
- **Attachments**: File attachments with presigned URLs
- **Notifications**: Email notifications for important events
- **Observability**: OpenTelemetry tracing, Prometheus metrics, structured logging
- **Security**: Rate limiting, CSRF protection, secure headers, input validation
- **Idempotency**: Safe retries for critical operations

## Tech Stack

- **Language**: Go 1.22+
- **Framework**: Gin
- **ORM**: GORM
- **Database**: PostgreSQL
- **Cache/Queue**: Redis (future)
- **Storage**: S3-compatible (MinIO)
- **Migrations**: golang-migrate
- **Config**: Environment variables
- **Logging**: zerolog
- **Metrics**: Prometheus
- **Tracing**: OpenTelemetry

## Quick Start

### Prerequisites

- Go 1.22+
- PostgreSQL 15+
- Docker & Docker Compose (for local development)

### Local Development

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd ledgerly-backend
   ```

2. **Start dependencies**
   ```bash
   docker-compose up -d postgres minio
   ```

3. **Set environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

4. **Install dependencies**
   ```bash
   make mod-tidy
   ```

5. **Run migrations**
   ```bash
   make migrate-up
   ```

6. **Seed database (optional)**
   ```bash
   make seed
   ```

7. **Run the application**
   ```bash
   make run
   ```

The API will be available at `http://localhost:8080`

### Using Docker

```bash
# Build and run with Docker Compose
docker-compose up --build
```

## Configuration

Create a `.env` file in the root directory with the following variables:

```env
# Server
PORT=8080
HOST=0.0.0.0
ENV=development
FRONTEND_URL=http://localhost:3000
CORS_ORIGINS=http://localhost:3000

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=ledgerly
DB_PASSWORD=password
DB_NAME=ledgerly
DB_SSL_MODE=disable

# Authentication
JWT_SECRET=your-super-secret-jwt-key-here
REFRESH_SECRET=your-super-secret-refresh-key-here
JWT_EXPIRY=15m
REFRESH_EXPIRY=168h
BCRYPT_COST=12
RESET_TOKEN_EXPIRY=1h
VERIFY_TOKEN_EXPIRY=24h

# SMTP (for notifications)
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASSWORD=your-app-password

# Features
ENABLE_CSRF=true
ENABLE_RECURRING=true
ENABLE_ATTACHMENTS=false
ENABLE_NOTIFICATIONS=true

# Storage (S3-compatible)
S3_ENDPOINT=http://localhost:9000
S3_BUCKET=ledgerly-attachments
S3_ACCESS_KEY=minioadmin
S3_SECRET_KEY=minioadmin
S3_REGION=us-east-1
S3_SECURE=false

# Rate Limiting
RATE_LIMIT_IP=100
RATE_LIMIT_USER=500
RATE_LIMIT_WINDOW=1m

# Observability
OTEL_SERVICE_NAME=ledgerly-backend
OTEL_EXPORTER_OTLP=
PROMETHEUS_PATH=/metrics

# FX API
FX_API_KEY=your-fx-api-key
```

## API Documentation

### Authentication

All API endpoints are prefixed with `/v1`.

#### Register
```http
POST /v1/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword",
  "name": "John Doe"
}
```

#### Login
```http
POST /v1/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword"
}
```

Response includes `access_token` and `refresh_token` cookies.

#### Get Current User
```http
GET /v1/auth/me
Authorization: Bearer <access_token>
```

### Groups

#### Create Group
```http
POST /v1/groups
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "name": "Trip to Paris",
  "currency": "EUR"
}
```

#### List Groups
```http
GET /v1/groups
Authorization: Bearer <access_token>
```

#### Get Group Details
```http
GET /v1/groups/{id}
Authorization: Bearer <access_token>
```

### Expenses

#### Create Expense
```http
POST /v1/groups/{groupId}/expenses
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "description": "Dinner at restaurant",
  "category": "Food",
  "currency": "EUR",
  "amount_minor": 5000,
  "date": "2024-01-15",
  "splits": [
    {
      "user_id": "user-uuid",
      "share_minor": 2500,
      "method": "equal"
    }
  ]
}
```

#### List Expenses
```http
GET /v1/groups/{groupId}/expenses?date_from=2024-01-01&date_to=2024-01-31&category=Food
Authorization: Bearer <access_token>
```

### Balances

#### Get Group Balances
```http
GET /v1/groups/{groupId}/balances
Authorization: Bearer <access_token>
```

Returns current balances and suggested settlements.

## Development

### Running Tests

```bash
make test
```

### Running Tests with Coverage

```bash
make test-coverage
```

### Linting

```bash
make lint
```

### Code Formatting

```bash
make fmt
```

### Database Migrations

Create a new migration:
```bash
make migrate-create name=add_new_table
```

Apply migrations:
```bash
make migrate-up
```

Rollback:
```bash
make migrate-down
```

## Deployment

### Production Configuration

For production deployment:

1. Set `ENV=production`
2. Use strong secrets for JWT keys
3. Configure proper database credentials
4. Set up SMTP for email notifications
5. Configure S3-compatible storage for attachments
6. Enable SSL/TLS
7. Set appropriate rate limits
8. Configure monitoring and alerting

### Docker Deployment

```bash
# Build production image
docker build -t ledgerly-backend:latest .

# Run with environment variables
docker run -p 8080:8080 --env-file .env ledgerly-backend:latest
```

### Kubernetes

See `deploy/` directory for Kubernetes manifests.

## Monitoring

### Metrics

Prometheus metrics are available at `/metrics`:

- Request count and duration
- Database query metrics
- Custom business metrics

### Tracing

OpenTelemetry traces are exported if `OTEL_EXPORTER_OTLP` is configured.

### Logging

Structured logs with correlation IDs and request IDs.

## Security

- JWT tokens with secure httpOnly cookies
- CSRF protection for state-changing endpoints
- Rate limiting per IP and user
- Input validation and sanitization
- bcrypt password hashing
- Secure headers (CSP, HSTS, etc.)
- Minimal data exposure

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Run `make check`
6. Submit a pull request

## License

This project is licensed under the MIT License.