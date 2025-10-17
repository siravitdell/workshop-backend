# GitHub Copilot Instructions - KBTG Backend API

## Project Overview
This is a KBTG-style Go backend API following Clean Architecture principles with Fiber web framework, GORM ORM, and SQLite database. The project implements a point transfer system between users with comprehensive audit trails.

## Architecture Guidelines

### Clean Architecture Layers
Follow strict layer separation with dependency inversion:

```
Domain ← Application ← Infrastructure
   ↑        ↑            ↑
   └── Interfaces ←─────┘
```

1. **Domain Layer** (`domain/entity/`): Core business logic, entities, and interfaces
2. **Application Layer** (`application/service/`): Business use cases and workflows
3. **Infrastructure Layer** (`infrastructure/`): Database, external services, concrete implementations
4. **Interface Layer** (`interfaces/`): HTTP handlers, routers, middleware

### Dependency Rules
- **Domain**: No external dependencies (only standard library)
- **Application**: Depends only on Domain
- **Infrastructure**: Implements Domain interfaces
- **Interface**: Depends on Application and Domain, never Infrastructure directly

## Code Style & Standards

### Package Structure
```go
// Package comments should describe purpose and architectural role
// domain/entity/user.go
package entity

// Business entities with comprehensive documentation
type User struct {
    ID              uint      `json:"id" gorm:"primaryKey"`
    FirstName       string    `json:"first_name" validate:"required,min=2,max=50"`
    LastName        string    `json:"last_name" validate:"required,min=2,max=50"`
    Email           string    `json:"email" validate:"required,email" gorm:"unique"`
    Phone           string    `json:"phone" validate:"required,e164" gorm:"unique"`
    MemberID        string    `json:"member_id" gorm:"unique"`
    Points          int       `json:"points" gorm:"default:0"`
    MembershipLevel string    `json:"membership_level" validate:"required,oneof=SILVER GOLD PLATINUM"`
    MembershipDate  time.Time `json:"membership_date"`
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}
```

### Interface Definitions
```go
// Repository interfaces in domain layer
type UserRepository interface {
    GetAll() ([]*User, error)
    GetByID(id uint) (*User, error)
    GetByEmail(email string) (*User, error)
    GetByMemberID(memberID string) (*User, error)
    Create(user *User) error
    Update(user *User) error
    Delete(id uint) error
}

// Service interfaces in domain layer
type UserService interface {
    GetAllUsers() ([]*User, error)
    GetUserByID(id uint) (*User, error)
    CreateUser(user *User) error
    UpdateUser(id uint, user *User) error
    DeleteUser(id uint) error
}
```

### Service Implementation Pattern
```go
// application/service/user_service.go
package service

import "backend/domain/entity"

type userService struct {
    userRepo entity.UserRepository
}

func NewUserService(userRepo entity.UserRepository) entity.UserService {
    return &userService{
        userRepo: userRepo,
    }
}

func (s *userService) CreateUser(user *entity.User) error {
    // Business validation
    if !user.IsValidMembershipLevel(user.MembershipLevel) {
        return errors.New("invalid membership level")
    }
    
    // Generate member ID
    user.MemberID = s.generateMemberID()
    user.MembershipDate = time.Now()
    
    return s.userRepo.Create(user)
}
```

### Repository Implementation Pattern
```go
// infrastructure/repository/user_repository.go
package repository

import (
    "backend/domain/entity"
    "gorm.io/gorm"
)

type userRepository struct {
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) entity.UserRepository {
    return &userRepository{db: db}
}

func (r *userRepository) Create(user *entity.User) error {
    return r.db.Create(user).Error
}

func (r *userRepository) GetByID(id uint) (*entity.User, error) {
    var user entity.User
    err := r.db.First(&user, id).Error
    if err != nil {
        return nil, err
    }
    return &user, nil
}
```

### Handler Implementation Pattern
```go
// interfaces/handler/user_handler.go
package handler

import (
    "backend/domain/entity"
    "strconv"
    "github.com/gofiber/fiber/v2"
    "gorm.io/gorm"
)

type UserHandler struct {
    userService entity.UserService
}

func NewUserHandler(userService entity.UserService) *UserHandler {
    return &UserHandler{userService: userService}
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
    var user entity.User
    if err := c.BodyParser(&user); err != nil {
        return c.Status(400).JSON(fiber.Map{
            "error": "Invalid request body",
        })
    }
    
    if err := h.userService.CreateUser(&user); err != nil {
        if err.Error() == "user already exists" {
            return c.Status(409).JSON(fiber.Map{
                "error": "User with this email already exists",
            })
        }
        return c.Status(500).JSON(fiber.Map{
            "error": "Failed to create user",
        })
    }
    
    return c.Status(201).JSON(user)
}
```

## Documentation Standards

### Function Documentation
```go
// CreateTransfer creates a new point transfer with atomic transaction.
// This method implements the core business logic for transferring points between users,
// including validation, idempotency checking, and audit trail creation.
//
// Business Rules:
//   - Sender must have sufficient points
//   - Sender and receiver must be different users
//   - Amount must be positive
//   - Transfer must be idempotent (same key = same result)
//
// Parameters:
//   - req: The transfer creation request containing user IDs, amount, and idempotency key
//
// Returns:
//   - *Transfer: The created transfer entity with complete audit information
//   - error: nil on success, business error describing the failure otherwise
//
// Example:
//   req := &entity.TransferCreateRequest{
//       FromUserID: 1,
//       ToUserID: 2,
//       Amount: 100,
//       IdempotencyKey: "unique-key-123",
//   }
//   transfer, err := service.CreateTransfer(req)
func (s *transferService) CreateTransfer(req *entity.TransferCreateRequest) (*entity.Transfer, error) {
    // Implementation
}
```

### Entity Method Documentation
```go
// GetFullName returns the user's full name by concatenating first and last names.
// This method provides a consistent way to display user names throughout the application.
//
// Returns:
//   - string: The formatted full name (FirstName + " " + LastName)
//
// Example:
//   user := &User{FirstName: "John", LastName: "Doe"}
//   fullName := user.GetFullName() // Returns "John Doe"
func (u *User) GetFullName() string {
    return u.FirstName + " " + u.LastName
}
```

## Testing Standards

### Test Structure
```go
// tests/unit/entity_test.go
package unit

import (
    "testing"
    "backend/domain/entity"
    testutils "backend/tests"
)

func TestUser_GetFullName(t *testing.T) {
    tests := []struct {
        name     string
        user     entity.User
        expected string
    }{
        {
            name: "valid full name",
            user: entity.User{
                FirstName: "John",
                LastName:  "Doe",
            },
            expected: "John Doe",
        },
        {
            name: "empty first name",
            user: entity.User{
                FirstName: "",
                LastName:  "Doe",
            },
            expected: " Doe",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := tt.user.GetFullName()
            testutils.AssertEqual(t, tt.expected, result)
        })
    }
}
```

### Test Utilities Usage
```go
// Use testutils for consistent assertions
testutils.AssertEqual(t, expected, actual)
testutils.AssertError(t, err)
testutils.AssertNoError(t, err)
testutils.AssertContains(t, haystack, needle)
```

## Error Handling Standards

### Domain Layer Errors
```go
// Define domain-specific errors
var (
    ErrUserNotFound = errors.New("user not found")
    ErrInsufficientPoints = errors.New("insufficient points for transfer")
    ErrInvalidMembershipLevel = errors.New("invalid membership level")
)
```

### Service Layer Error Handling
```go
func (s *userService) GetUserByID(id uint) (*entity.User, error) {
    user, err := s.userRepo.GetByID(id)
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, entity.ErrUserNotFound
        }
        return nil, fmt.Errorf("failed to get user: %w", err)
    }
    return user, nil
}
```

### Handler Layer Error Handling
```go
func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
    id, err := strconv.ParseUint(c.Params("id"), 10, 32)
    if err != nil {
        return c.Status(400).JSON(fiber.Map{
            "error": "Invalid user ID",
        })
    }

    user, err := h.userService.GetUserByID(uint(id))
    if err != nil {
        if errors.Is(err, entity.ErrUserNotFound) {
            return c.Status(404).JSON(fiber.Map{
                "error": "User not found",
            })
        }
        return c.Status(500).JSON(fiber.Map{
            "error": "Internal server error",
        })
    }

    return c.JSON(user)
}
```

## Database & GORM Standards

### Entity Tags
```go
type User struct {
    ID       uint   `json:"id" gorm:"primaryKey"`
    Name     string `json:"name" validate:"required,min=2,max=100" gorm:"not null"`
    Email    string `json:"email" validate:"required,email" gorm:"unique;not null"`
    Points   int    `json:"points" gorm:"default:0;check:points >= 0"`
}
```

### Migration Patterns
```go
func (db *Database) AutoMigrate() error {
    return db.DB.AutoMigrate(
        &entity.User{},
        &entity.Transfer{},
        &entity.PointLedger{},
    )
}
```

## API Response Standards

### Success Responses
```go
// Single resource
return c.JSON(user)

// Collection with metadata
return c.JSON(fiber.Map{
    "data": transfers,
    "pagination": fiber.Map{
        "page":       page,
        "page_size":  pageSize,
        "total":      total,
        "total_pages": (total + pageSize - 1) / pageSize,
    },
})
```

### Error Responses
```go
// Client errors (4xx)
return c.Status(400).JSON(fiber.Map{
    "error": "Invalid request format",
    "details": "Amount must be positive",
})

// Server errors (5xx)
return c.Status(500).JSON(fiber.Map{
    "error": "Internal server error",
})
```

## Transaction Management

### Service Layer Transactions
```go
func (s *transferService) CreateTransfer(req *entity.TransferCreateRequest) (*entity.Transfer, error) {
    return s.db.Transaction(func(tx *gorm.DB) (*entity.Transfer, error) {
        // 1. Validate and lock sender
        sender, err := s.userRepo.GetByIDForUpdate(tx, req.FromUserID)
        if err != nil {
            return nil, err
        }

        // 2. Create transfer record
        transfer := &entity.Transfer{
            FromUserID: req.FromUserID,
            ToUserID:   req.ToUserID,
            Amount:     req.Amount,
            Status:     entity.TransferStatusPending,
        }
        
        // 3. Update points and create ledger entries
        // ... implementation
        
        return transfer, nil
    })
}
```

## Configuration Management

### Environment-based Config
```go
type Config struct {
    App      AppConfig      `json:"app"`
    Server   ServerConfig   `json:"server"`
    Database DatabaseConfig `json:"database"`
}

func Load() (*Config, error) {
    cfg := &Config{}
    
    // Load with defaults and validation
    cfg.Server.Port = getEnvAsInt("SERVER_PORT", 3000)
    cfg.Database.DSN = getEnv("DATABASE_URL", "users.db")
    
    return cfg, cfg.Validate()
}
```

## Import Standards

### Package Import Order
```go
package handler

import (
    // Standard library
    "strconv"
    "time"

    // Third-party packages
    "github.com/gofiber/fiber/v2"
    "gorm.io/gorm"

    // Local packages (domain first, then others alphabetically)
    "backend/domain/entity"
)
```

## File Naming Conventions

- Entities: `user.go`, `transfer.go`
- Services: `user_service.go`, `transfer_service.go`
- Repositories: `user_repository.go`, `transfer_repository.go`
- Handlers: `user_handler.go`, `transfer_handler.go`
- Tests: `entity_test.go`, `service_test.go`

## Project Commands (Makefile)

Use these commands for development:
- `make run` - Start development server
- `make test` - Run all tests
- `make test-coverage` - Run tests with coverage
- `make build` - Build application
- `make docker-build` - Build Docker image
- `make lint` - Run code quality checks
- `make format` - Format code

## Module Path

Always use `backend/` as the module prefix for internal imports:
- `backend/domain/entity`
- `backend/application/service`
- `backend/infrastructure/repository`
- `backend/interfaces/handler`

## When Adding New Features

1. **Start with Domain**: Define entities and interfaces
2. **Implement Application**: Create service layer with business logic
3. **Add Infrastructure**: Implement repository with database access
4. **Create Interface**: Add HTTP handlers and routes
5. **Write Tests**: Unit tests for each layer
6. **Update Documentation**: API documentation and README

Follow this structure strictly to maintain clean architecture principles and ensure consistency with the existing KBTG-style codebase.