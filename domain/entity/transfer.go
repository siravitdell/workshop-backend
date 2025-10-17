package entity

import "time"

// TransferStatus represents the status of a transfer
type TransferStatus string

const (
	TransferStatusPending    TransferStatus = "pending"
	TransferStatusProcessing TransferStatus = "processing"
	TransferStatusCompleted  TransferStatus = "completed"
	TransferStatusFailed     TransferStatus = "failed"
	TransferStatusCancelled  TransferStatus = "cancelled"
	TransferStatusReversed   TransferStatus = "reversed"
)

// Transfer entity represents a point transfer
type Transfer struct {
	ID             uint           `json:"transferId" gorm:"primaryKey;column:id"`
	FromUserID     uint           `json:"fromUserId" gorm:"column:from_user_id;not null"`
	ToUserID       uint           `json:"toUserId" gorm:"column:to_user_id;not null"`
	Amount         int            `json:"amount" gorm:"not null;check:amount > 0"`
	Status         TransferStatus `json:"status" gorm:"not null;check:status IN ('pending','processing','completed','failed','cancelled','reversed')"`
	Note           *string        `json:"note,omitempty" gorm:"column:note"`
	IdempotencyKey string         `json:"idemKey" gorm:"column:idempotency_key;unique;not null"`
	CreatedAt      time.Time      `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt      time.Time      `json:"updatedAt" gorm:"column:updated_at"`
	CompletedAt    *time.Time     `json:"completedAt,omitempty" gorm:"column:completed_at"`
	FailReason     *string        `json:"failReason,omitempty" gorm:"column:fail_reason"`
}

// TableName specifies the table name for Transfer
func (Transfer) TableName() string {
	return "transfers"
}

// EventType represents the type of point ledger event
type EventType string

const (
	EventTypeTransferOut EventType = "transfer_out"
	EventTypeTransferIn  EventType = "transfer_in"
	EventTypeAdjust      EventType = "adjust"
	EventTypeEarn        EventType = "earn"
	EventTypeRedeem      EventType = "redeem"
)

// PointLedger entity represents a point transaction record
type PointLedger struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	UserID       uint      `json:"userId" gorm:"column:user_id;not null"`
	Change       int       `json:"change" gorm:"not null"` // +receive / -send
	BalanceAfter int       `json:"balanceAfter" gorm:"column:balance_after;not null"`
	EventType    EventType `json:"eventType" gorm:"column:event_type;not null;check:event_type IN ('transfer_out','transfer_in','adjust','earn','redeem')"`
	TransferID   *uint     `json:"transferId,omitempty" gorm:"column:transfer_id"`
	Reference    *string   `json:"reference,omitempty"`
	Metadata     *string   `json:"metadata,omitempty"` // JSON text
	CreatedAt    time.Time `json:"createdAt" gorm:"column:created_at"`
}

// TableName specifies the table name for PointLedger
func (PointLedger) TableName() string {
	return "point_ledger"
}

// TransferCreateRequest represents the request to create a transfer
type TransferCreateRequest struct {
	FromUserID uint    `json:"fromUserId" validate:"required,min=1"`
	ToUserID   uint    `json:"toUserId" validate:"required,min=1"`
	Amount     int     `json:"amount" validate:"required,min=1"`
	Note       *string `json:"note,omitempty" validate:"omitempty,max=512"`
}

// TransferListQuery represents query parameters for transfer list
type TransferListQuery struct {
	UserID   uint `json:"userId" validate:"required,min=1"`
	Page     int  `json:"page" validate:"min=1"`
	PageSize int  `json:"pageSize" validate:"min=1,max=200"`
}

// TransferRepository interface defines the contract for transfer data access
type TransferRepository interface {
	Create(transfer *Transfer) error
	GetByIdempotencyKey(key string) (*Transfer, error)
	GetByUserID(userID uint, page, pageSize int) ([]*Transfer, int, error)
}

// PointLedgerRepository interface defines the contract for point ledger data access
type PointLedgerRepository interface {
	Create(ledger *PointLedger) error
	GetByUserID(userID uint, page, pageSize int) ([]*PointLedger, int, error)
	GetCurrentBalance(userID uint) (int, error)
}

// TransferService interface defines the contract for transfer business logic
type TransferService interface {
	CreateTransfer(req *TransferCreateRequest) (*Transfer, error)
	GetTransferByIdempotencyKey(key string) (*Transfer, error)
	GetTransfersByUserID(userID uint, page, pageSize int) ([]*Transfer, int, error)
}
