package entity

import "time"

// User entity represents the core business model
type User struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	FirstName       string    `json:"firstName" gorm:"not null"`
	LastName        string    `json:"lastName" gorm:"not null"`
	Phone           string    `json:"phone" gorm:"unique;not null"`
	Email           string    `json:"email" gorm:"unique;not null"`
	MembershipDate  time.Time `json:"membershipDate" gorm:"not null"`
	MembershipLevel string    `json:"membershipLevel" gorm:"not null"` // Gold, Silver, Bronze, Platinum
	Points          int       `json:"points" gorm:"default:0"`
	MemberID        string    `json:"memberID" gorm:"unique;not null"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// UserRepository interface defines the contract for data access
type UserRepository interface {
	GetAll() ([]*User, error)
	GetByID(id uint) (*User, error)
	Create(user *User) error
	Update(user *User) error
	Delete(id uint) error
}

// UserService interface defines the contract for business logic
type UserService interface {
	GetAllUsers() ([]*User, error)
	GetUserByID(id uint) (*User, error)
	CreateUser(user *User) error
	UpdateUser(id uint, user *User) error
	DeleteUser(id uint) error
}
