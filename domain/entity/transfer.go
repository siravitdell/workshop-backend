// Package entity contains transfer-related business entities and interfaces.
// This module handles point transfers between users and maintains audit trails
// through the point ledger system, ensuring complete transaction transparency.
package entity

import (
	"fmt"
	"time"
)

// TransferStatus represents the possible states of a point transfer transaction.
// This enum ensures type safety and provides clear status tracking throughout
// the transfer lifecycle, supporting complex business workflows and error handling.
type TransferStatus string

// Transfer status constants define all possible states in the transfer lifecycle.
// These statuses support idempotent operations and provide clear audit trails.
const (
	// TransferStatusPending indicates a transfer has been initiated but not yet processed
	TransferStatusPending TransferStatus = "pending"

	// TransferStatusProcessing indicates a transfer is currently being executed
	TransferStatusProcessing TransferStatus = "processing"

	// TransferStatusCompleted indicates a transfer has been successfully executed
	TransferStatusCompleted TransferStatus = "completed"

	// TransferStatusFailed indicates a transfer could not be completed due to an error
	TransferStatusFailed TransferStatus = "failed"

	// TransferStatusCancelled indicates a transfer was cancelled before processing
	TransferStatusCancelled TransferStatus = "cancelled"

	// TransferStatusReversed indicates a completed transfer was reversed due to business rules
	TransferStatusReversed TransferStatus = "reversed"
)

// Transfer represents a point transfer operation between two users in the KBTG system.
// This entity encapsulates all information needed to track, process, and audit
// point transfers while maintaining data integrity and supporting idempotent operations.
//
// Business Rules:
//   - Amount must be positive (enforced by database constraint)
//   - FromUserID and ToUserID must be different (enforced by business logic)
//   - IdempotencyKey ensures duplicate requests are handled safely
//   - Status transitions follow a strict lifecycle
//   - CompletedAt is set only when status becomes "completed"
//
// Example:
//
//	transfer := &Transfer{
//	    FromUserID:     1,
//	    ToUserID:       2,
//	    Amount:         100,
//	    Status:         TransferStatusPending,
//	    IdempotencyKey: "unique-key-123",
//	}
type Transfer struct {
	// ID is the primary key for the transfer record
	ID uint `json:"transferId" gorm:"primaryKey;column:id"`

	// FromUserID identifies the user sending points (required)
	FromUserID uint `json:"fromUserId" gorm:"column:from_user_id;not null;index"`

	// ToUserID identifies the user receiving points (required)
	ToUserID uint `json:"toUserId" gorm:"column:to_user_id;not null;index"`

	// Amount represents the number of points being transferred (must be positive)
	Amount int `json:"amount" gorm:"not null;check:amount > 0"`

	// Status tracks the current state of the transfer
	Status TransferStatus `json:"status" gorm:"not null;check:status IN ('pending','processing','completed','failed','cancelled','reversed');index"`

	// Note is an optional description or memo for the transfer
	Note *string `json:"note,omitempty" gorm:"column:note;size:512"`

	// IdempotencyKey ensures idempotent operations and prevents duplicate transfers
	IdempotencyKey string `json:"idemKey" gorm:"column:idempotency_key;unique;not null;size:255"`

	// CreatedAt timestamp when the transfer was initiated
	CreatedAt time.Time `json:"createdAt" gorm:"column:created_at;autoCreateTime"`

	// UpdatedAt timestamp when the transfer was last modified
	UpdatedAt time.Time `json:"updatedAt" gorm:"column:updated_at;autoUpdateTime"`

	// CompletedAt timestamp when the transfer was completed (nullable)
	CompletedAt *time.Time `json:"completedAt,omitempty" gorm:"column:completed_at"`

	// FailReason contains error details if the transfer failed (nullable)
	FailReason *string `json:"failReason,omitempty" gorm:"column:fail_reason;size:1024"`
}

// TableName specifies the database table name for Transfer entities.
// This method implements the GORM Tabler interface for custom table naming.
func (Transfer) TableName() string {
	return "transfers"
}

// IsCompleted checks if the transfer has reached a final completed state.
// This method provides a convenient way to check transfer completion status.
//
// Returns:
//   - bool: true if the transfer is completed, false otherwise
func (t *Transfer) IsCompleted() bool {
	return t.Status == TransferStatusCompleted
}

// IsFailed checks if the transfer has reached a final failed state.
// This method helps identify transfers that require attention or retry logic.
//
// Returns:
//   - bool: true if the transfer has failed, false otherwise
func (t *Transfer) IsFailed() bool {
	return t.Status == TransferStatusFailed
}

// CanBeReversed determines if the transfer is eligible for reversal.
// Only completed transfers can be reversed according to business rules.
//
// Returns:
//   - bool: true if the transfer can be reversed, false otherwise
func (t *Transfer) CanBeReversed() bool {
	return t.Status == TransferStatusCompleted
}

// EventType represents the type of point ledger transaction.
// This enum provides type safety and clear categorization of all point movements
// in the system, supporting comprehensive audit trails and reporting.
type EventType string

// Point ledger event type constants define all possible point transaction types.
// These types enable detailed tracking of point movements and their sources.
const (
	// EventTypeTransferOut represents points deducted due to outgoing transfer
	EventTypeTransferOut EventType = "transfer_out"

	// EventTypeTransferIn represents points received from incoming transfer
	EventTypeTransferIn EventType = "transfer_in"

	// EventTypeAdjust represents manual point adjustments by administrators
	EventTypeAdjust EventType = "adjust"

	// EventTypeEarn represents points earned through system activities
	EventTypeEarn EventType = "earn"

	// EventTypeRedeem represents points spent/redeemed for rewards
	EventTypeRedeem EventType = "redeem"
)

// PointLedger represents an immutable record of point balance changes for audit purposes.
// This entity maintains a complete transaction history for each user, enabling
// balance reconstruction, audit trails, and dispute resolution.
//
// Design Principles:
//   - Immutable records (no updates, only inserts)
//   - Complete audit trail with balance snapshots
//   - Support for various transaction types
//   - Referential integrity with transfers and users
//
// Example:
//
//	ledger := &PointLedger{
//	    UserID:       1,
//	    Change:       -100,
//	    BalanceAfter: 900,
//	    EventType:    EventTypeTransferOut,
//	    TransferID:   &transferID,
//	}
type PointLedger struct {
	// ID is the primary key for the ledger record
	ID uint `json:"id" gorm:"primaryKey"`

	// UserID identifies the user whose points changed (required, indexed)
	UserID uint `json:"userId" gorm:"column:user_id;not null;index"`

	// Change represents the point delta (+positive for credit, -negative for debit)
	Change int `json:"change" gorm:"not null"`

	// BalanceAfter shows the user's point balance after this transaction
	BalanceAfter int `json:"balanceAfter" gorm:"column:balance_after;not null"`

	// EventType categorizes the reason for the point change
	EventType EventType `json:"eventType" gorm:"column:event_type;not null;check:event_type IN ('transfer_out','transfer_in','adjust','earn','redeem');index"`

	// TransferID links to the transfer that caused this ledger entry (nullable)
	TransferID *uint `json:"transferId,omitempty" gorm:"column:transfer_id;index"`

	// Reference stores external reference numbers or identifiers (nullable)
	Reference *string `json:"reference,omitempty" gorm:"size:255"`

	// Metadata stores additional transaction details as JSON (nullable)
	Metadata *string `json:"metadata,omitempty" gorm:"type:text"`

	// CreatedAt timestamp when the ledger entry was created (immutable)
	CreatedAt time.Time `json:"createdAt" gorm:"column:created_at;autoCreateTime"`
}

// TableName specifies the database table name for PointLedger entities.
// This method implements the GORM Tabler interface for custom table naming.
func (PointLedger) TableName() string {
	return "point_ledger"
}

// IsCredit determines if this ledger entry represents a point credit.
// This method provides a convenient way to identify point increases.
//
// Returns:
//   - bool: true if the change is positive (credit), false otherwise
func (pl *PointLedger) IsCredit() bool {
	return pl.Change > 0
}

// IsDebit determines if this ledger entry represents a point debit.
// This method provides a convenient way to identify point decreases.
//
// Returns:
//   - bool: true if the change is negative (debit), false otherwise
func (pl *PointLedger) IsDebit() bool {
	return pl.Change < 0
}

// TransferCreateRequest represents the input data for creating a new point transfer.
// This struct validates and sanitizes transfer requests from external interfaces,
// ensuring data integrity before processing business logic.
//
// Validation Rules:
//   - FromUserID and ToUserID must be positive integers
//   - Amount must be positive
//   - Note is optional but limited to 512 characters
//   - FromUserID and ToUserID must be different (enforced by service layer)
type TransferCreateRequest struct {
	// FromUserID identifies the user sending points (required, minimum 1)
	FromUserID uint `json:"fromUserId" validate:"required,min=1"`

	// ToUserID identifies the user receiving points (required, minimum 1)
	ToUserID uint `json:"toUserId" validate:"required,min=1"`

	// Amount specifies how many points to transfer (required, minimum 1)
	Amount int `json:"amount" validate:"required,min=1"`

	// Note provides an optional description for the transfer (max 512 characters)
	Note *string `json:"note,omitempty" validate:"omitempty,max=512"`
}

// IsValid performs business rule validation on the transfer request.
// This method checks that users are different and amount is reasonable.
//
// Returns:
//   - bool: true if the request is valid, false otherwise
//   - error: nil if valid, error describing validation failure otherwise
func (req *TransferCreateRequest) IsValid() (bool, error) {
	if req.FromUserID == req.ToUserID {
		return false, fmt.Errorf("cannot transfer points to the same user")
	}
	if req.Amount <= 0 {
		return false, fmt.Errorf("transfer amount must be positive")
	}
	return true, nil
}

// TransferListQuery represents pagination and filtering parameters for transfer queries.
// This struct supports efficient pagination and user-specific filtering of transfer history.
type TransferListQuery struct {
	// UserID filters transfers for a specific user (required, minimum 1)
	UserID uint `json:"userId" validate:"required,min=1"`

	// Page specifies which page of results to return (minimum 1, default 1)
	Page int `json:"page" validate:"min=1"`

	// PageSize specifies how many results per page (minimum 1, maximum 200, default 20)
	PageSize int `json:"pageSize" validate:"min=1,max=200"`
}

// GetOffset calculates the database offset for pagination based on page and page size.
// This method provides a convenient way to convert page-based pagination to offset-based queries.
//
// Returns:
//   - int: the calculated offset for database queries
func (q *TransferListQuery) GetOffset() int {
	if q.Page <= 0 {
		q.Page = 1
	}
	return (q.Page - 1) * q.PageSize
}

// GetLimit returns the page size limit for database queries.
// This method ensures a reasonable default page size if not specified.
//
// Returns:
//   - int: the page size limit (default 20 if not set)
func (q *TransferListQuery) GetLimit() int {
	if q.PageSize <= 0 {
		return 20
	}
	if q.PageSize > 200 {
		return 200
	}
	return q.PageSize
}

// TransferRepository defines the contract for transfer data access operations.
// This interface follows the Repository pattern, providing a clean abstraction
// over data storage while supporting complex queries and atomic operations.
type TransferRepository interface {
	// Create persists a new transfer to the data store.
	// This method should handle idempotency key constraints and foreign key validation.
	//
	// Parameters:
	//   - transfer: The transfer entity to create
	//
	// Returns:
	//   - error: nil on success, error describing failure otherwise
	Create(transfer *Transfer) error

	// GetByIdempotencyKey retrieves a transfer by its idempotency key.
	// This method supports idempotent transfer operations and duplicate detection.
	//
	// Parameters:
	//   - key: The unique idempotency key
	//
	// Returns:
	//   - *Transfer: the transfer if found, nil if not found
	//   - error: nil on success, error describing failure otherwise
	GetByIdempotencyKey(key string) (*Transfer, error)

	// GetByUserID retrieves transfers for a specific user with pagination.
	// This method supports efficient querying of transfer history.
	//
	// Parameters:
	//   - userID: The user identifier
	//   - page: Page number (1-based)
	//   - pageSize: Number of results per page
	//
	// Returns:
	//   - []*Transfer: slice of transfers for the user
	//   - int: total count of transfers for pagination
	//   - error: nil on success, error describing failure otherwise
	GetByUserID(userID uint, page, pageSize int) ([]*Transfer, int, error)
}

// PointLedgerRepository defines the contract for point ledger data access operations.
// This interface provides access to the immutable point transaction audit trail,
// supporting balance calculations and transaction history queries.
type PointLedgerRepository interface {
	// Create persists a new point ledger entry to the data store.
	// This method should ensure atomic operations and referential integrity.
	//
	// Parameters:
	//   - ledger: The point ledger entry to create
	//
	// Returns:
	//   - error: nil on success, error describing failure otherwise
	Create(ledger *PointLedger) error

	// GetByUserID retrieves point ledger entries for a specific user with pagination.
	// This method supports efficient querying of transaction history.
	//
	// Parameters:
	//   - userID: The user identifier
	//   - page: Page number (1-based)
	//   - pageSize: Number of results per page
	//
	// Returns:
	//   - []*PointLedger: slice of ledger entries for the user
	//   - int: total count of entries for pagination
	//   - error: nil on success, error describing failure otherwise
	GetByUserID(userID uint, page, pageSize int) ([]*PointLedger, int, error)

	// GetCurrentBalance calculates the current point balance for a user.
	// This method aggregates all ledger entries to determine the current balance.
	//
	// Parameters:
	//   - userID: The user identifier
	//
	// Returns:
	//   - int: the current point balance
	//   - error: nil on success, error describing failure otherwise
	GetCurrentBalance(userID uint) (int, error)
}

// TransferService defines the contract for transfer business logic operations.
// This interface encapsulates all transfer-related use cases, including
// validation, atomic operations, and audit trail maintenance.
type TransferService interface {
	// CreateTransfer processes a new point transfer with full business logic validation.
	// This method handles idempotency, balance validation, atomic operations,
	// and audit trail creation.
	//
	// Parameters:
	//   - req: The transfer creation request with validation
	//
	// Returns:
	//   - *Transfer: the created transfer entity
	//   - error: nil on success, error describing failure otherwise
	CreateTransfer(req *TransferCreateRequest) (*Transfer, error)

	// GetTransferByIdempotencyKey retrieves a transfer by its idempotency key.
	// This method supports idempotent operations and duplicate request handling.
	//
	// Parameters:
	//   - key: The unique idempotency key
	//
	// Returns:
	//   - *Transfer: the transfer if found, nil if not found
	//   - error: nil on success, error describing failure otherwise
	GetTransferByIdempotencyKey(key string) (*Transfer, error)

	// GetTransfersByUserID retrieves transfer history for a user with pagination.
	// This method provides access to both sent and received transfers.
	//
	// Parameters:
	//   - userID: The user identifier
	//   - page: Page number (1-based)
	//   - pageSize: Number of results per page
	//
	// Returns:
	//   - []*Transfer: slice of transfers involving the user
	//   - int: total count of transfers for pagination
	//   - error: nil on success, error describing failure otherwise
	GetTransfersByUserID(userID uint, page, pageSize int) ([]*Transfer, int, error)
}
