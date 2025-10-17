# Development Guide

## Getting Started

This guide will help you set up your development environment and contribute to the KBTG Backend API project.

## Prerequisites

### Required Software
- **Go 1.21+**: [Download Go](https://golang.org/dl/)
- **Git**: For version control
- **VS Code** (recommended): With Go extension
- **SQLite**: For local database development
- **curl** or **Postman**: For API testing

### Optional Tools
- **Docker**: For containerized development
- **Make**: For build automation
- **golangci-lint**: For code linting

## Environment Setup

### 1. Clone and Setup
```bash
# Clone the repository
git clone <repository-url>
cd backend

# Install dependencies
go mod tidy

# Verify Go installation
go version

# Verify project setup
go run server.go
```

### 2. IDE Configuration

#### VS Code Extensions
- **Go** (by Google): Essential Go support
- **Go Test Explorer**: Test runner integration
- **REST Client**: For API testing
- **SQLite Viewer**: Database inspection

#### VS Code Settings (.vscode/settings.json)
```json
{
    "go.useLanguageServer": true,
    "go.formatTool": "goimports",
    "go.lintTool": "golangci-lint",
    "go.testFlags": ["-v"],
    "go.coverOnSave": true,
    "editor.formatOnSave": true,
    "go.buildTags": "integration"
}
```

## Project Structure

```
backend/
├── server.go                    # Application entry point
├── go.mod                      # Go module definition
├── go.sum                      # Dependencies lock file
├── README.md                   # Project documentation
├── result.yaml                 # OpenAPI specification
├── database.md                 # Database documentation
├── docs/                       # Additional documentation
│   ├── architecture.md         # Architecture guide
│   ├── development.md          # This file
│   └── deployment.md           # Deployment guide
├── domain/                     # Domain layer
│   └── entity/
│       ├── user.go            # User entity and interfaces
│       └── transfer.go        # Transfer entities
├── application/                # Application layer
│   └── service/
│       ├── user_service.go    # User business logic
│       └── transfer_service.go # Transfer business logic
├── infrastructure/             # Infrastructure layer
│   ├── database/
│   │   └── database.go        # Database configuration
│   └── repository/
│       ├── user_repository.go # User data access
│       └── transfer_repository.go # Transfer data access
├── interfaces/                 # Interface layer
│   ├── handler/
│   │   ├── user_handler.go    # User HTTP handlers
│   │   └── transfer_handler.go # Transfer HTTP handlers
│   └── router/
│       └── router.go          # Route definitions
└── tests/                     # Test files (to be created)
    ├── unit/                  # Unit tests
    ├── integration/           # Integration tests
    └── fixtures/              # Test data
```

## Development Workflow

### 1. Feature Development

#### Branch Strategy
```bash
# Create feature branch
git checkout -b feature/your-feature-name

# Work on your feature
# ... make changes ...

# Commit your changes
git add .
git commit -m "feat: add new feature description"

# Push and create PR
git push origin feature/your-feature-name
```

#### Commit Message Convention
Follow [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>[optional scope]: <description>

[optional body]

[optional footer(s)]
```

**Types:**
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation changes
- `style`: Code style changes (formatting, etc.)
- `refactor`: Code refactoring
- `test`: Adding or modifying tests
- `chore`: Maintenance tasks

**Examples:**
```
feat(user): add user authentication endpoint
fix(transfer): resolve amount validation issue
docs(api): update endpoint documentation
refactor(service): improve error handling
test(user): add unit tests for user service
```

### 2. Code Style Guidelines

#### Go Standards
```bash
# Format code
go fmt ./...

# Check for common issues
go vet ./...

# Run linter (if installed)
golangci-lint run
```

#### Naming Conventions
- **Packages**: lowercase, single word
- **Functions**: camelCase, exported functions start with uppercase
- **Variables**: camelCase, be descriptive
- **Constants**: ALL_CAPS or camelCase
- **Interfaces**: end with "Interface" for clarity

#### Code Organization
```go
// Order: imports, constants, variables, types, functions
package main

import (
    // Standard library first
    "fmt"
    "net/http"
    
    // Third-party packages
    "github.com/gofiber/fiber/v2"
    
    // Local packages
    "your-project/domain/entity"
)

// Constants
const (
    DefaultPort = 3000
)

// Variables
var (
    db *gorm.DB
)

// Types
type Server struct {
    app *fiber.App
}

// Functions
func NewServer() *Server {
    return &Server{
        app: fiber.New(),
    }
}
```

### 3. Testing Guidelines

#### Unit Tests
```go
// user_service_test.go
package service

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

func TestUserService_CreateUser(t *testing.T) {
    // Arrange
    mockRepo := &MockUserRepository{}
    service := NewUserService(mockRepo)
    
    user := &entity.User{
        Name:  "Test User",
        Email: "test@example.com",
    }
    
    mockRepo.On("Create", user).Return(nil)
    
    // Act
    err := service.CreateUser(user)
    
    // Assert
    assert.NoError(t, err)
    mockRepo.AssertExpectations(t)
}
```

#### Integration Tests
```go
// handler_test.go
package handler

import (
    "bytes"
    "encoding/json"
    "net/http/httptest"
    "testing"
    
    "github.com/gofiber/fiber/v2"
    "github.com/stretchr/testify/assert"
)

func TestUserHandler_CreateUser(t *testing.T) {
    // Setup test app
    app := fiber.New()
    handler := NewUserHandler(mockService)
    app.Post("/users", handler.CreateUser)
    
    // Prepare request
    user := map[string]interface{}{
        "name":  "Test User",
        "email": "test@example.com",
    }
    body, _ := json.Marshal(user)
    
    // Make request
    req := httptest.NewRequest("POST", "/users", bytes.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    
    resp, _ := app.Test(req)
    
    // Assert
    assert.Equal(t, 201, resp.StatusCode)
}
```

#### Running Tests
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test -run TestUserService_CreateUser ./application/service

# Run tests with verbose output
go test -v ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### 4. API Development

#### Adding New Endpoints

1. **Define Entity** (if needed)
```go
// domain/entity/new_entity.go
type NewEntity struct {
    ID   uint   `json:"id" gorm:"primaryKey"`
    Name string `json:"name" validate:"required"`
}
```

2. **Create Repository Interface and Implementation**
```go
// domain/entity/new_entity.go
type NewEntityRepositoryInterface interface {
    Create(entity *NewEntity) error
    GetByID(id uint) (*NewEntity, error)
}

// infrastructure/repository/new_entity_repository.go
type NewEntityRepository struct {
    db *gorm.DB
}

func (r *NewEntityRepository) Create(entity *NewEntity) error {
    return r.db.Create(entity).Error
}
```

3. **Create Service**
```go
// application/service/new_entity_service.go
type NewEntityService struct {
    repo repository.NewEntityRepositoryInterface
}

func (s *NewEntityService) CreateEntity(entity *entity.NewEntity) error {
    // Business logic here
    return s.repo.Create(entity)
}
```

4. **Create Handler**
```go
// interfaces/handler/new_entity_handler.go
type NewEntityHandler struct {
    service service.NewEntityServiceInterface
}

func (h *NewEntityHandler) CreateEntity(c *fiber.Ctx) error {
    // HTTP handling logic
}
```

5. **Register Routes**
```go
// interfaces/router/router.go
func SetupRoutes(app *fiber.App, handlers *Handlers) {
    api := app.Group("/api/v1")
    api.Post("/entities", handlers.NewEntity.CreateEntity)
}
```

#### API Testing
```bash
# Test new endpoint
curl -X POST http://localhost:3000/entities \
  -H "Content-Type: application/json" \
  -d '{"name": "Test Entity"}'
```

### 5. Database Development

#### Migrations
```go
// Add to database.go
func AutoMigrate(db *gorm.DB) error {
    return db.AutoMigrate(
        &entity.User{},
        &entity.Transfer{},
        &entity.PointLedger{},
        // Add new entities here
    )
}
```

#### Database Testing
```go
// Use in-memory SQLite for tests
func setupTestDB() *gorm.DB {
    db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    db.AutoMigrate(&entity.User{}, &entity.Transfer{})
    return db
}
```

### 6. Documentation

#### Code Comments
```go
// UserService handles business logic for user operations.
// It provides methods for creating, updating, and managing users
// while enforcing business rules and validation.
type UserService struct {
    userRepo repository.UserRepositoryInterface
}

// CreateUser creates a new user after validating business rules.
// It checks for duplicate emails and validates membership levels.
//
// Parameters:
//   - user: The user entity to create
//
// Returns:
//   - error: nil on success, error describing the failure otherwise
//
// Example:
//   user := &entity.User{Name: "John", Email: "john@example.com"}
//   err := service.CreateUser(user)
func (s *UserService) CreateUser(user *entity.User) error {
    // Implementation
}
```

#### API Documentation
Update `result.yaml` when adding new endpoints:

```yaml
paths:
  /entities:
    post:
      summary: Create new entity
      requestBody:
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/NewEntity'
      responses:
        '201':
          description: Entity created successfully
```

## Debugging

### VS Code Debugging
1. Set breakpoints in your code
2. Press F5 or use Run > Start Debugging
3. Choose "Go: Launch Package"

### Debug Configuration (.vscode/launch.json)
```json
{
    "version": "0.2.0",
    "configurations": [
        {
            "name": "Launch Server",
            "type": "go",
            "request": "launch",
            "mode": "auto",
            "program": "${workspaceFolder}/server.go",
            "env": {
                "PORT": "3000"
            },
            "args": []
        }
    ]
}
```

### Logging
```go
import "log"

// Add structured logging
log.Printf("User created: ID=%d, Email=%s", user.ID, user.Email)

// Error logging
if err != nil {
    log.Printf("Failed to create user: %v", err)
    return err
}
```

## Performance Optimization

### Database Optimization
- Use appropriate indexes
- Optimize N+1 queries with preloading
- Use database transactions for consistency

### Memory Management
- Avoid memory leaks in goroutines
- Use object pooling for frequently allocated objects
- Profile memory usage with `go tool pprof`

### HTTP Performance
- Use appropriate HTTP status codes
- Implement caching where appropriate
- Compress responses when beneficial

## Common Issues and Solutions

### Build Issues
```bash
# Clear module cache
go clean -modcache

# Update dependencies
go get -u ./...

# Verify dependencies
go mod verify
```

### Database Issues
```bash
# Reset database (development only)
rm users.db
go run server.go  # Will recreate database
```

### Port Already in Use
```bash
# Find process using port
lsof -i :3000

# Kill process
kill -9 <PID>
```

## Best Practices

### Security
- Validate all inputs
- Use HTTPS in production
- Implement rate limiting
- Don't log sensitive information

### Error Handling
- Return meaningful error messages
- Use appropriate HTTP status codes
- Log errors for debugging
- Don't expose internal errors to clients

### Code Quality
- Write tests for all business logic
- Use meaningful variable names
- Keep functions small and focused
- Document public APIs

### Performance
- Use database indexes appropriately
- Implement pagination for large datasets
- Cache frequently accessed data
- Monitor application performance

## Additional Resources

- [Go Documentation](https://golang.org/doc/)
- [Fiber Documentation](https://docs.gofiber.io/)
- [GORM Documentation](https://gorm.io/)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Go Code Review Guidelines](https://github.com/golang/go/wiki/CodeReviewComments)