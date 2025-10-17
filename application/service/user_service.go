package service

import (
	"backend/domain/entity"
	"strconv"
	"time"
)

// userService implements entity.UserService
type userService struct {
	userRepo entity.UserRepository
}

// NewUserService creates a new user service
func NewUserService(userRepo entity.UserRepository) entity.UserService {
	return &userService{
		userRepo: userRepo,
	}
}

// GetAllUsers retrieves all users
func (s *userService) GetAllUsers() ([]*entity.User, error) {
	return s.userRepo.GetAll()
}

// GetUserByID retrieves a user by ID
func (s *userService) GetUserByID(id uint) (*entity.User, error) {
	return s.userRepo.GetByID(id)
}

// CreateUser creates a new user with business logic
func (s *userService) CreateUser(user *entity.User) error {
	// Business logic: Set membership date if not provided
	if user.MembershipDate.IsZero() {
		user.MembershipDate = time.Now()
	}

	// Business logic: Generate member ID if not provided
	if user.MemberID == "" {
		user.MemberID = s.generateMemberID()
	}

	// Business logic: Validate membership level
	if !s.isValidMembershipLevel(user.MembershipLevel) {
		user.MembershipLevel = "Bronze" // Default level
	}

	return s.userRepo.Create(user)
}

// UpdateUser updates an existing user
func (s *userService) UpdateUser(id uint, updatedUser *entity.User) error {
	// Check if user exists
	existingUser, err := s.userRepo.GetByID(id)
	if err != nil {
		return err
	}

	// Business logic: Preserve certain fields if not provided
	if updatedUser.MemberID == "" {
		updatedUser.MemberID = existingUser.MemberID
	}
	if updatedUser.MembershipDate.IsZero() {
		updatedUser.MembershipDate = existingUser.MembershipDate
	}

	// Business logic: Validate membership level
	if updatedUser.MembershipLevel != "" && !s.isValidMembershipLevel(updatedUser.MembershipLevel) {
		updatedUser.MembershipLevel = existingUser.MembershipLevel
	}

	// Set the ID for update
	updatedUser.ID = id
	updatedUser.CreatedAt = existingUser.CreatedAt // Preserve creation time

	return s.userRepo.Update(updatedUser)
}

// DeleteUser deletes a user by ID
func (s *userService) DeleteUser(id uint) error {
	return s.userRepo.Delete(id)
}

// generateMemberID generates a unique member ID
func (s *userService) generateMemberID() string {
	// Business logic for generating member ID
	timestamp := time.Now().Unix()
	return "LBK" + strconv.FormatInt(timestamp%1000000, 10)
}

// isValidMembershipLevel validates membership level
func (s *userService) isValidMembershipLevel(level string) bool {
	validLevels := []string{"Bronze", "Silver", "Gold", "Platinum"}
	for _, validLevel := range validLevels {
		if level == validLevel {
			return true
		}
	}
	return false
}
