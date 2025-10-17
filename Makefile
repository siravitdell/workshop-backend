# KBTG Backend API Makefile
# This Makefile provides common development tasks following KBTG DevOps practices
# Usage: make [target]

# Application settings
APP_NAME := kbtg-backend
VERSION := $(shell git describe --tags --always --dirty)
BUILD_TIME := $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
GIT_COMMIT := $(shell git rev-parse --short HEAD)

# Go settings
GO_VERSION := 1.21
GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)
CGO_ENABLED := 1

# Build settings
BUILD_DIR := ./build
BINARY_NAME := $(APP_NAME)
BINARY_PATH := $(BUILD_DIR)/$(BINARY_NAME)

# Docker settings
DOCKER_IMAGE := $(APP_NAME)
DOCKER_TAG := $(VERSION)
DOCKERFILE := Dockerfile

# Test settings
TEST_TIMEOUT := 30s
COVERAGE_DIR := ./coverage
COVERAGE_FILE := $(COVERAGE_DIR)/coverage.out
COVERAGE_HTML := $(COVERAGE_DIR)/coverage.html

# Linting tools
GOLANGCI_LINT_VERSION := v1.55.2
GOLANGCI_LINT := $(shell which golangci-lint)

# Colors for output
RED := \033[31m
GREEN := \033[32m
YELLOW := \033[33m
BLUE := \033[34m
MAGENTA := \033[35m
CYAN := \033[36m
WHITE := \033[37m
RESET := \033[0m

# Default target
.DEFAULT_GOAL := help

.PHONY: help
help: ## Display this help message
	@echo "$(CYAN)KBTG Backend API - Available Commands$(RESET)"
	@echo ""
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "$(GREEN)%-15s$(RESET) %s\n", $$1, $$2}' $(MAKEFILE_LIST)
	@echo ""
	@echo "$(YELLOW)Examples:$(RESET)"
	@echo "  make dev          # Start development server"
	@echo "  make test         # Run all tests"
	@echo "  make build        # Build production binary"
	@echo "  make docker       # Build Docker image"
	@echo ""

# ==============================================================================
# Development Commands
# ==============================================================================

.PHONY: dev
dev: ## Start development server with auto-reload
	@echo "$(BLUE)Starting development server...$(RESET)"
	@go run server.go

.PHONY: run
run: build ## Build and run the application
	@echo "$(BLUE)Running $(BINARY_NAME)...$(RESET)"
	@$(BINARY_PATH)

.PHONY: deps
deps: ## Download and tidy dependencies
	@echo "$(BLUE)Downloading dependencies...$(RESET)"
	@go mod download
	@go mod tidy
	@go mod verify

.PHONY: deps-update
deps-update: ## Update all dependencies
	@echo "$(BLUE)Updating dependencies...$(RESET)"
	@go get -u ./...
	@go mod tidy

.PHONY: generate
generate: ## Generate code (if needed)
	@echo "$(BLUE)Generating code...$(RESET)"
	@go generate ./...

# ==============================================================================
# Build Commands
# ==============================================================================

.PHONY: build
build: clean deps ## Build production binary
	@echo "$(BLUE)Building $(BINARY_NAME) for $(GOOS)/$(GOARCH)...$(RESET)"
	@mkdir -p $(BUILD_DIR)
	@CGO_ENABLED=$(CGO_ENABLED) GOOS=$(GOOS) GOARCH=$(GOARCH) go build \
		-ldflags "-X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME) -X main.gitCommit=$(GIT_COMMIT)" \
		-o $(BINARY_PATH) \
		server.go
	@echo "$(GREEN)✓ Build completed: $(BINARY_PATH)$(RESET)"

.PHONY: build-linux
build-linux: ## Build Linux binary
	@echo "$(BLUE)Building $(BINARY_NAME) for linux/amd64...$(RESET)"
	@mkdir -p $(BUILD_DIR)
	@CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build \
		-ldflags "-X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME) -X main.gitCommit=$(GIT_COMMIT)" \
		-o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 \
		server.go
	@echo "$(GREEN)✓ Linux build completed$(RESET)"

.PHONY: build-windows
build-windows: ## Build Windows binary
	@echo "$(BLUE)Building $(BINARY_NAME) for windows/amd64...$(RESET)"
	@mkdir -p $(BUILD_DIR)
	@CGO_ENABLED=1 GOOS=windows GOARCH=amd64 go build \
		-ldflags "-X main.version=$(VERSION) -X main.buildTime=$(BUILD_TIME) -X main.gitCommit=$(GIT_COMMIT)" \
		-o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe \
		server.go
	@echo "$(GREEN)✓ Windows build completed$(RESET)"

.PHONY: build-all
build-all: build-linux build-windows build ## Build for all platforms

# ==============================================================================
# Test Commands
# ==============================================================================

.PHONY: test
test: ## Run all tests
	@echo "$(BLUE)Running tests...$(RESET)"
	@go test -v -timeout $(TEST_TIMEOUT) ./...

.PHONY: test-short
test-short: ## Run short tests only
	@echo "$(BLUE)Running short tests...$(RESET)"
	@go test -short -v ./...

.PHONY: test-race
test-race: ## Run tests with race detection
	@echo "$(BLUE)Running tests with race detection...$(RESET)"
	@go test -race -v ./...

.PHONY: test-cover
test-cover: ## Run tests with coverage report
	@echo "$(BLUE)Running tests with coverage...$(RESET)"
	@mkdir -p $(COVERAGE_DIR)
	@go test -coverprofile=$(COVERAGE_FILE) ./...
	@go tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
	@echo "$(GREEN)✓ Coverage report generated: $(COVERAGE_HTML)$(RESET)"
	@go tool cover -func=$(COVERAGE_FILE) | tail -1

.PHONY: test-integration
test-integration: ## Run integration tests
	@echo "$(BLUE)Running integration tests...$(RESET)"
	@go test -tags=integration -v ./...

.PHONY: test-benchmark
test-benchmark: ## Run benchmark tests
	@echo "$(BLUE)Running benchmark tests...$(RESET)"
	@go test -bench=. -benchmem ./...

.PHONY: test-watch
test-watch: ## Watch for changes and run tests
	@echo "$(BLUE)Watching for changes and running tests...$(RESET)"
	@which fswatch > /dev/null || (echo "$(RED)fswatch not installed. Install with: brew install fswatch$(RESET)" && exit 1)
	@fswatch -o . -e ".*" -i "\\.go$$" | xargs -n1 -I{} make test-short

# ==============================================================================
# Code Quality Commands
# ==============================================================================

.PHONY: lint
lint: lint-install ## Run linter
	@echo "$(BLUE)Running linter...$(RESET)"
	@golangci-lint run ./...

.PHONY: lint-fix
lint-fix: lint-install ## Run linter with auto-fix
	@echo "$(BLUE)Running linter with auto-fix...$(RESET)"
	@golangci-lint run --fix ./...

.PHONY: lint-install
lint-install: ## Install golangci-lint if not present
	@if [ ! -f "$(GOLANGCI_LINT)" ]; then \
		echo "$(BLUE)Installing golangci-lint $(GOLANGCI_LINT_VERSION)...$(RESET)"; \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $$(go env GOPATH)/bin $(GOLANGCI_LINT_VERSION); \
	fi

.PHONY: fmt
fmt: ## Format Go code
	@echo "$(BLUE)Formatting code...$(RESET)"
	@go fmt ./...
	@goimports -w .

.PHONY: vet
vet: ## Run go vet
	@echo "$(BLUE)Running go vet...$(RESET)"
	@go vet ./...

.PHONY: check
check: fmt vet lint test ## Run all code quality checks

.PHONY: security
security: ## Run security analysis
	@echo "$(BLUE)Running security analysis...$(RESET)"
	@which gosec > /dev/null || go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	@gosec ./...

# ==============================================================================
# Docker Commands
# ==============================================================================

.PHONY: docker
docker: ## Build Docker image
	@echo "$(BLUE)Building Docker image: $(DOCKER_IMAGE):$(DOCKER_TAG)$(RESET)"
	@docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) -f $(DOCKERFILE) .
	@docker tag $(DOCKER_IMAGE):$(DOCKER_TAG) $(DOCKER_IMAGE):latest
	@echo "$(GREEN)✓ Docker image built: $(DOCKER_IMAGE):$(DOCKER_TAG)$(RESET)"

.PHONY: docker-run
docker-run: docker ## Build and run Docker container
	@echo "$(BLUE)Running Docker container...$(RESET)"
	@docker run --rm -p 3000:3000 \
		-e PORT=3000 \
		-e DB_PATH=/data/users.db \
		-v $$(pwd)/data:/data \
		$(DOCKER_IMAGE):$(DOCKER_TAG)

.PHONY: docker-compose-up
docker-compose-up: ## Start services with docker-compose
	@echo "$(BLUE)Starting services with docker-compose...$(RESET)"
	@docker-compose up -d

.PHONY: docker-compose-down
docker-compose-down: ## Stop services with docker-compose
	@echo "$(BLUE)Stopping services with docker-compose...$(RESET)"
	@docker-compose down

.PHONY: docker-compose-logs
docker-compose-logs: ## View docker-compose logs
	@docker-compose logs -f

# ==============================================================================
# Database Commands
# ==============================================================================

.PHONY: db-reset
db-reset: ## Reset database (development only)
	@echo "$(YELLOW)⚠️  Resetting database...$(RESET)"
	@rm -f users.db
	@echo "$(GREEN)✓ Database reset completed$(RESET)"

.PHONY: db-backup
db-backup: ## Backup database
	@echo "$(BLUE)Backing up database...$(RESET)"
	@mkdir -p ./backups
	@cp users.db ./backups/users_backup_$$(date +%Y%m%d_%H%M%S).db
	@echo "$(GREEN)✓ Database backup completed$(RESET)"

.PHONY: db-migrate
db-migrate: ## Run database migrations
	@echo "$(BLUE)Running database migrations...$(RESET)"
	@go run server.go --migrate-only
	@echo "$(GREEN)✓ Database migrations completed$(RESET)"

# ==============================================================================
# Documentation Commands
# ==============================================================================

.PHONY: docs
docs: ## Generate documentation
	@echo "$(BLUE)Generating documentation...$(RESET)"
	@go doc -all ./... > docs/godoc.txt
	@echo "$(GREEN)✓ Documentation generated$(RESET)"

.PHONY: docs-serve
docs-serve: ## Serve documentation locally
	@echo "$(BLUE)Starting documentation server...$(RESET)"
	@godoc -http=:6060 -play
	@echo "$(GREEN)Documentation available at http://localhost:6060$(RESET)"

.PHONY: api-docs
api-docs: ## Generate API documentation from OpenAPI spec
	@echo "$(BLUE)Generating API documentation...$(RESET)"
	@which swagger > /dev/null || (echo "$(RED)swagger not installed. Install with: go install github.com/go-swagger/go-swagger/cmd/swagger@latest$(RESET)" && exit 1)
	@swagger generate spec -o docs/swagger.json
	@echo "$(GREEN)✓ API documentation generated$(RESET)"

# ==============================================================================
# Release Commands
# ==============================================================================

.PHONY: tag
tag: ## Create a new git tag
	@echo "$(BLUE)Current tags:$(RESET)"
	@git tag -l | tail -5
	@echo "$(YELLOW)Enter new tag version (e.g., v1.0.0):$(RESET)"
	@read version; \
	git tag -a $$version -m "Release $$version"; \
	echo "$(GREEN)✓ Tag $$version created$(RESET)"

.PHONY: release
release: check build-all docker ## Create a release (run tests, build all platforms, create Docker image)
	@echo "$(GREEN)✓ Release build completed$(RESET)"
	@echo "$(BLUE)Artifacts:$(RESET)"
	@ls -la $(BUILD_DIR)/
	@echo "$(BLUE)Docker image: $(DOCKER_IMAGE):$(DOCKER_TAG)$(RESET)"

# ==============================================================================
# Utility Commands
# ==============================================================================

.PHONY: clean
clean: ## Clean build artifacts
	@echo "$(BLUE)Cleaning build artifacts...$(RESET)"
	@rm -rf $(BUILD_DIR)
	@rm -rf $(COVERAGE_DIR)
	@go clean -cache
	@echo "$(GREEN)✓ Clean completed$(RESET)"

.PHONY: install-tools
install-tools: ## Install development tools
	@echo "$(BLUE)Installing development tools...$(RESET)"
	@go install golang.org/x/tools/cmd/goimports@latest
	@go install golang.org/x/tools/cmd/godoc@latest
	@go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
	@go install github.com/go-swagger/go-swagger/cmd/swagger@latest
	@$(MAKE) lint-install
	@echo "$(GREEN)✓ Development tools installed$(RESET)"

.PHONY: env
env: ## Show environment information
	@echo "$(CYAN)Environment Information:$(RESET)"
	@echo "$(BLUE)Go Version:$(RESET) $$(go version)"
	@echo "$(BLUE)GOOS:$(RESET) $(GOOS)"
	@echo "$(BLUE)GOARCH:$(RESET) $(GOARCH)"
	@echo "$(BLUE)CGO_ENABLED:$(RESET) $(CGO_ENABLED)"
	@echo "$(BLUE)App Name:$(RESET) $(APP_NAME)"
	@echo "$(BLUE)Version:$(RESET) $(VERSION)"
	@echo "$(BLUE)Build Time:$(RESET) $(BUILD_TIME)"
	@echo "$(BLUE)Git Commit:$(RESET) $(GIT_COMMIT)"

.PHONY: health
health: ## Check application health
	@echo "$(BLUE)Checking application health...$(RESET)"
	@curl -f http://localhost:3000/health || echo "$(RED)Application not responding$(RESET)"

.PHONY: deps-graph
deps-graph: ## Generate dependency graph
	@echo "$(BLUE)Generating dependency graph...$(RESET)"
	@go mod graph | grep -v '@v' | cut -d' ' -f1 | sort | uniq
	@echo "$(GREEN)✓ Dependency graph generated$(RESET)"

# ==============================================================================
# Performance Commands
# ==============================================================================

.PHONY: profile
profile: ## Run performance profiling
	@echo "$(BLUE)Running performance profiling...$(RESET)"
	@go test -cpuprofile=cpu.prof -memprofile=mem.prof -bench=. ./...
	@echo "$(GREEN)✓ Profiling completed$(RESET)"
	@echo "$(BLUE)View CPU profile: go tool pprof cpu.prof$(RESET)"
	@echo "$(BLUE)View Memory profile: go tool pprof mem.prof$(RESET)"

.PHONY: load-test
load-test: ## Run load tests (requires running server)
	@echo "$(BLUE)Running load tests...$(RESET)"
	@which ab > /dev/null || (echo "$(RED)Apache Bench (ab) not installed$(RESET)" && exit 1)
	@ab -n 1000 -c 10 http://localhost:3000/users
	@echo "$(GREEN)✓ Load test completed$(RESET)"

# ==============================================================================
# CI/CD Commands
# ==============================================================================

.PHONY: ci
ci: deps fmt vet lint test-race security ## Run CI pipeline locally
	@echo "$(GREEN)✓ CI pipeline completed successfully$(RESET)"

.PHONY: pre-commit
pre-commit: fmt vet lint test-short ## Run pre-commit checks
	@echo "$(GREEN)✓ Pre-commit checks passed$(RESET)"

# ==============================================================================
# Help Debugging
# ==============================================================================

.PHONY: debug-vars
debug-vars: ## Debug Makefile variables
	@echo "$(CYAN)Makefile Variables:$(RESET)"
	@echo "APP_NAME: $(APP_NAME)"
	@echo "VERSION: $(VERSION)"
	@echo "BUILD_TIME: $(BUILD_TIME)"
	@echo "GIT_COMMIT: $(GIT_COMMIT)"
	@echo "BINARY_PATH: $(BINARY_PATH)"
	@echo "DOCKER_IMAGE: $(DOCKER_IMAGE)"
	@echo "DOCKER_TAG: $(DOCKER_TAG)"
	@echo "COVERAGE_FILE: $(COVERAGE_FILE)"

# Check for required tools
.PHONY: check-tools
check-tools: ## Check if required tools are installed
	@echo "$(BLUE)Checking required tools...$(RESET)"
	@which go > /dev/null || (echo "$(RED)Go not installed$(RESET)" && exit 1)
	@which git > /dev/null || (echo "$(RED)Git not installed$(RESET)" && exit 1)
	@which docker > /dev/null || echo "$(YELLOW)Docker not installed (optional)$(RESET)"
	@which docker-compose > /dev/null || echo "$(YELLOW)Docker Compose not installed (optional)$(RESET)"
	@echo "$(GREEN)✓ Tool check completed$(RESET)"