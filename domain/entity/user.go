// Package entity contains the core business entities and interfaces for the KBTG Backend API.
// This package follows Clean Architecture principles by defining domain entities
// and repository/service interfaces without any external dependencies.
package entity

import "time"

// User represents a customer in the KBTG system with membership and point management capabilities.
// This entity encapsulates all user-related business rules and serves as the core model
// for user management operations throughout the application.
//
// Business Rules:
//   - Email and Phone must be unique across all users
//   - MemberID must be unique and auto-generated
//   - Points cannot be negative (enforced by business logic)
//   - MembershipLevel must be one of: SILVER, GOLD, PLATINUM
//   - MembershipDate tracks when the user joined the system
//
// Example:
//
//	user := &User{
//	    FirstName:       "John",
//	    LastName:        "Doe",
//	    Email:          "john.doe@example.com",
//	    Phone:          "+66812345678",
//	    MembershipLevel: "GOLD",
//	    MembershipDate:  time.Now(),
//	}
type User struct {
	// ID is the primary key for the user record
	ID uint `json:"id" gorm:"primaryKey"`

	// FirstName is the user's given name (required, max 100 characters)
	FirstName string `json:"firstName" gorm:"not null;size:100"`

	// LastName is the user's family name (required, max 100 characters)
	LastName string `json:"lastName" gorm:"not null;size:100"`

	// Phone is the user's phone number (unique, required, max 20 characters)
	Phone string `json:"phone" gorm:"unique;not null;size:20"`

	// Email is the user's email address (unique, required, max 255 characters)
	Email string `json:"email" gorm:"unique;not null;size:255"`

	// MembershipDate tracks when the user became a member
	MembershipDate time.Time `json:"membershipDate" gorm:"not null"`

	// MembershipLevel defines the user's tier (SILVER, GOLD, PLATINUM)
	MembershipLevel string `json:"membershipLevel" gorm:"not null;size:20"`

	// Points represents the user's current point balance (default: 0)
	Points int `json:"points" gorm:"default:0"`

	// MemberID is a unique identifier for the member (auto-generated)
	MemberID string `json:"memberID" gorm:"unique;not null;size:50"`

	// CreatedAt timestamp when the record was created
	CreatedAt time.Time `json:"createdAt" gorm:"autoCreateTime"`

	// UpdatedAt timestamp when the record was last updated
	UpdatedAt time.Time `json:"updatedAt" gorm:"autoUpdateTime"`
}

// GetFullName returns the user's complete name by combining first and last names.
// This method provides a convenient way to display the user's full name in UI components.
//
// Returns:
//   - string: The user's full name in "FirstName LastName" format
//
// Example:
//
//	user := &User{FirstName: "John", LastName: "Doe"}
//	fullName := user.GetFullName() // Returns "John Doe"
func (u *User) GetFullName() string {
	return u.FirstName + " " + u.LastName
}

// IsValidMembershipLevel validates if the provided membership level is allowed.
// This method enforces business rules for valid membership tiers.
//
// Parameters:
//   - level: The membership level to validate
//
// Returns:
//   - bool: true if the level is valid, false otherwise
//
// Valid levels: SILVER, GOLD, PLATINUM
func (u *User) IsValidMembershipLevel(level string) bool {
	validLevels := map[string]bool{
		"SILVER":   true,
		"GOLD":     true,
		"PLATINUM": true,
	}
	return validLevels[level]
}

// CanTransferPoints checks if the user has sufficient points for a transfer operation.
// This method implements business logic for point transfer validation.
//
// Parameters:
//   - amount: The number of points to transfer
//
// Returns:
//   - bool: true if the user has sufficient points, false otherwise
func (u *User) CanTransferPoints(amount int) bool {
	return u.Points >= amount && amount > 0
}

// UserRepository defines the contract for user data access operations.
// This interface follows the Repository pattern from Clean Architecture,
// allowing the domain layer to define data access contracts without
// depending on specific database implementations.
//
// All methods should handle errors gracefully and return appropriate
// error messages for different failure scenarios (not found, duplicate, etc.).
type UserRepository interface {
	// GetAll retrieves all users from the data store.
	// Returns an empty slice if no users exist.
	//
	// Returns:
	//   - []*User: slice of all users
	//   - error: nil on success, error describing failure otherwise
	GetAll() ([]*User, error)

	// GetByID retrieves a specific user by their unique identifier.
	//
	// Parameters:
	//   - id: The unique user identifier
	//
	// Returns:
	//   - *User: the user if found, nil if not found
	//   - error: nil on success, error describing failure otherwise
	GetByID(id uint) (*User, error)

	// Create persists a new user to the data store.
	// The method should validate uniqueness constraints and auto-generate
	// fields like MemberID if not provided.
	//
	// Parameters:
	//   - user: The user entity to create
	//
	// Returns:
	//   - error: nil on success, error describing failure otherwise
	//     (e.g., duplicate email, validation errors)
	Create(user *User) error

	// Update modifies an existing user in the data store.
	// Only provided fields should be updated, maintaining data integrity.
	//
	// Parameters:
	//   - user: The user entity with updated values
	//
	// Returns:
	//   - error: nil on success, error describing failure otherwise
	//     (e.g., user not found, validation errors)
	Update(user *User) error

	// Delete removes a user from the data store by their unique identifier.
	// This operation should handle cascading deletes for related entities.
	//
	// Parameters:
	//   - id: The unique user identifier
	//
	// Returns:
	//   - error: nil on success, error describing failure otherwise
	//     (e.g., user not found, foreign key constraints)
	Delete(id uint) error
}

// UserService defines the contract for user business logic operations.
// This interface encapsulates all user-related use cases and business rules,
// providing a clean boundary between the application layer and external interfaces.
//
// Implementations should handle validation, business rule enforcement,
// and coordination between multiple repositories when needed.
type UserService interface {
	// GetAllUsers retrieves all users with business logic applied.
	// This may include filtering, sorting, or data enrichment.
	//
	// Returns:
	//   - []*User: slice of all users
	//   - error: nil on success, error describing failure otherwise
	GetAllUsers() ([]*User, error)

	// GetUserByID retrieves a specific user by ID with business validation.
	//
	// Parameters:
	//   - id: The unique user identifier
	//
	// Returns:
	//   - *User: the user if found and valid
	//   - error: nil on success, error describing failure otherwise
	GetUserByID(id uint) (*User, error)

	// CreateUser creates a new user with business rule validation.
	// This includes validating membership levels, generating member IDs,
	// and ensuring data consistency.
	//
	// Parameters:
	//   - user: The user entity to create
	//
	// Returns:
	//   - error: nil on success, error describing failure otherwise
	CreateUser(user *User) error

	// UpdateUser modifies an existing user with business rule validation.
	// Certain fields may be restricted from updates based on business rules.
	//
	// Parameters:
	//   - id: The unique user identifier
	//   - user: The user entity with updated values
	//
	// Returns:
	//   - error: nil on success, error describing failure otherwise
	UpdateUser(id uint, user *User) error

	// DeleteUser removes a user with business rule enforcement.
	// This may include checks for pending transactions or other constraints.
	//
	// Parameters:
	//   - id: The unique user identifier
	//
	// Returns:
	//   - error: nil on success, error describing failure otherwise
	DeleteUser(id uint) error
}
