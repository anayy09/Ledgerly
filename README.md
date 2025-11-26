# Ledgerly Full-Stack Integration

Ledgerly is a secure, production-ready expense tracking application with a Next.js frontend and Go backend.

## Architecture

- **Frontend**: Next.js 14 + Chakra UI v3 + TanStack Query
- **Backend**: Go + Gin + GORM + PostgreSQL
- **Auth**: JWT + httpOnly cookies + CSRF protection
- **Storage**: MinIO for attachments
- **Deployment**: Docker + Nginx reverse proxy

## Environment Variables

### Backend (.env)

```bash
# Server
PORT=8080
HOST=0.0.0.0
ENV=development
FRONTEND_URL=http://localhost:3000
COOKIE_DOMAIN=localhost

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=ledgerly
DB_PASSWORD=password
DB_NAME=ledgerly
DB_SSL_MODE=disable

# Auth
JWT_SECRET=your-jwt-secret-here
REFRESH_SECRET=your-refresh-secret-here
JWT_EXPIRY=15m
REFRESH_EXPIRY=168h
BCRYPT_COST=12
ENABLE_CSRF=true

# Storage
S3_ENDPOINT=http://localhost:9000
S3_BUCKET=ledgerly-attachments
S3_ACCESS_KEY=minioadmin
S3_SECRET_KEY=minioadmin
S3_REGION=us-east-1
S3_SECURE=false

# Features
ENABLE_ATTACHMENTS=false
ENABLE_RECURRING=true
ENABLE_NOTIFICATIONS=true

# Rate Limiting
RATE_LIMIT_IP=100
RATE_LIMIT_USER=500
RATE_LIMIT_WINDOW=1m

# Observability
OTEL_SERVICE_NAME=ledgerly-backend
PROMETHEUS_PATH=/metrics

# FX
FX_API_KEY=your-fx-api-key

# SMTP
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=your-email@gmail.com
SMTP_PASSWORD=your-app-password
SMTP_FROM=your-email@gmail.com
```

### Frontend (.env.local)

```bash
NEXT_PUBLIC_API_BASE_URL=http://localhost:8080/v1
NEXT_PUBLIC_APP_NAME=Ledgerly
NEXT_PUBLIC_ENV=development
```

## Running Locally

### Prerequisites

- Docker and Docker Compose
- Go 1.22+
- Node 18+

### Quick Start

1. Clone the repository
2. Copy `.env.example` files and fill in secrets
3. Run `docker-compose up -d` from the root directory
4. The app will be available at http://localhost:3000

### Manual Setup

#### Backend

```bash
cd ledgerly-backend
go mod tidy
go run ./cmd/ledgerly
```

#### Frontend

```bash
cd ledgerly-frontend
npm install
npm run dev
```

## API Endpoints

### Authentication

- `POST /v1/auth/register` - Register user
- `POST /v1/auth/login` - Login (sets httpOnly cookies)
- `POST /v1/auth/refresh` - Refresh tokens
- `POST /v1/auth/logout` - Logout
- `GET /v1/auth/me` - Get current user

### Groups

- `POST /v1/groups` - Create group
- `GET /v1/groups` - List user's groups
- `GET /v1/groups/:id` - Get group details
- `PATCH /v1/groups/:id` - Update group
- `DELETE /v1/groups/:id` - Delete group
- `POST /v1/groups/:id/members` - Add member
- `DELETE /v1/groups/:id/members/:userId` - Remove member

### Expenses

- `POST /v1/expenses` - Create expense (with idempotency)
- `GET /v1/expenses/:id` - Get expense
- `PUT /v1/expenses/:id` - Update expense
- `DELETE /v1/expenses/:id` - Delete expense
- `GET /v1/groups/:id/expenses` - List group expenses (paginated)

### Balances

- `GET /v1/groups/:id/balances` - Get group balances

### Settlements

- `POST /v1/groups/:id/settlements` - Create settlement (with idempotency)
- `GET /v1/groups/:id/settlements` - List settlements
- `GET /v1/groups/:id/settlements/suggest` - Suggest settlements

### Error Codes

- `AUTH_INVALID` - Invalid credentials
- `AUTH_EXPIRED` - Token expired
- `AUTH_FORBIDDEN` - Forbidden action
- `GROUP_NOT_FOUND` - Group not found
- `GROUP_ACCESS_DENIED` - No access to group
- `EXPENSE_NOT_FOUND` - Expense not found
- `EXPENSE_CONFLICT` - Idempotency conflict
- `VALIDATION_ERROR` - Invalid input
- `RATE_LIMITED` - Too many requests
- `INTERNAL_ERROR` - Server error

## Sample Flows

### Create Group and Add Expenses

1. User logs in, gets JWT in httpOnly cookie
2. POST /v1/groups - Create group with members
3. POST /v1/expenses - Add expense with splits
4. GET /v1/groups/:id/balances - View balances
5. POST /v1/groups/:id/settlements - Settle debts

### Money Handling

- All amounts in minor units (e.g., 12345 = $123.45)
- Currencies as ISO 4217 codes
- Exchange rates scaled by 1e6

## Security

- httpOnly cookies for access/refresh tokens
- CSRF protection with double-submit cookie
- CORS restricted to frontend origin
- Rate limiting and input validation
- HSTS and security headers in production

## Deployment

### Production Docker Compose

Use the root `docker-compose.yml` for production with Nginx.

### Nginx Config

```nginx
server {
    listen 80;
    server_name your-domain.com;

    location /api {
        proxy_pass http://backend:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    location / {
        proxy_pass http://frontend:3000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## Testing

### E2E Tests

```bash
cd ledgerly-frontend
npx playwright test
```

### Backend Tests

```bash
cd ledgerly-backend
go test ./...
```

## Extending Features

- Add new expense categories in models
- Implement recurring expenses with cron jobs
- Add analytics endpoints for charts
- Integrate with payment providers for settlements

## Health Checks

- GET /health - Application health
- GET /metrics - Prometheus metrics