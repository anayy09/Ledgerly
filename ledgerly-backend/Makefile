.PHONY: build run test clean docker-build docker-run migrate-up migrate-down seed lint vet fmt mod-tidy

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=ledgerly
BINARY_UNIX=$(BINARY_NAME)_unix

# Build the project
build:
	$(GOBUILD) -o $(BINARY_NAME) -v ./cmd/ledgerly

# Run the project
run:
	$(GOCMD) run ./cmd/ledgerly

# Test the project
test:
	$(GOTEST) -v ./...

# Clean build files
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_UNIX)

# Run tests with coverage
test-coverage:
	$(GOTEST) -race -coverprofile=coverage.out -covermode=atomic ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Lint the code
lint:
	golangci-lint run

# Vet the code
vet:
	$(GOCMD) vet ./...

# Format the code
fmt:
	$(GOCMD) fmt ./...

# Tidy modules
mod-tidy:
	$(GOMOD) tidy

# Download dependencies
deps:
	$(GOMOD) download

# Build for Linux
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_UNIX) -v ./cmd/ledgerly

# Docker build
docker-build:
	docker build -t ledgerly-backend .

# Docker run
docker-run:
	docker run -p 8080:8080 ledgerly-backend

# Docker compose up
docker-up:
	docker-compose up -d

# Docker compose down
docker-down:
	docker-compose down

# Run migrations up
migrate-up:
	migrate -path migrations -database "postgres://ledgerly:password@localhost:5432/ledgerly?sslmode=disable" up

# Run migrations down
migrate-down:
	migrate -path migrations -database "postgres://ledgerly:password@localhost:5432/ledgerly?sslmode=disable" down

# Create new migration
migrate-create:
	@echo "Usage: make migrate-create name=migration_name"
	migrate create -ext sql -dir migrations -seq $(name)

# Seed the database
seed:
	$(GOCMD) run ./scripts/seed.go

# Generate mocks (if using mockery)
mocks:
	@echo "Generating mocks..."
	# mockery --all --output ./mocks

# Check for security issues
security:
	gosec ./...

# Run all checks
check: fmt vet lint security test