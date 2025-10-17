package service

import (
	"backend/domain/entity"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// transferService implements entity.TransferService
type transferService struct {
	db              *gorm.DB
	transferRepo    entity.TransferRepository
	pointLedgerRepo entity.PointLedgerRepository
	userRepo        entity.UserRepository
}

// NewTransferService creates a new transfer service
func NewTransferService(
	db *gorm.DB,
	transferRepo entity.TransferRepository,
	pointLedgerRepo entity.PointLedgerRepository,
	userRepo entity.UserRepository,
) entity.TransferService {
	return &transferService{
		db:              db,
		transferRepo:    transferRepo,
		pointLedgerRepo: pointLedgerRepo,
		userRepo:        userRepo,
	}
}

// CreateTransfer creates a new point transfer with atomic transaction
func (s *transferService) CreateTransfer(req *entity.TransferCreateRequest) (*entity.Transfer, error) {
	// Validate business rules
	if req.FromUserID == req.ToUserID {
		return nil, errors.New("cannot transfer to yourself")
	}

	// Check if users exist
	_, err := s.userRepo.GetByID(req.FromUserID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("sender user not found")
		}
		return nil, fmt.Errorf("failed to fetch sender: %v", err)
	}

	_, err = s.userRepo.GetByID(req.ToUserID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("receiver user not found")
		}
		return nil, fmt.Errorf("failed to fetch receiver: %v", err)
	}

	// Check sender's balance
	senderBalance, err := s.pointLedgerRepo.GetCurrentBalance(req.FromUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get sender balance: %v", err)
	}

	if senderBalance < req.Amount {
		return nil, errors.New("insufficient balance")
	}

	// Generate idempotency key
	idempotencyKey, err := s.generateIdempotencyKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate idempotency key: %v", err)
	}

	// Create transfer record
	transfer := &entity.Transfer{
		FromUserID:     req.FromUserID,
		ToUserID:       req.ToUserID,
		Amount:         req.Amount,
		Status:         entity.TransferStatusPending,
		Note:           req.Note,
		IdempotencyKey: idempotencyKey,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// Execute transfer in transaction
	err = s.db.Transaction(func(tx *gorm.DB) error {
		// Create transfer record
		if err := tx.Create(transfer).Error; err != nil {
			return fmt.Errorf("failed to create transfer: %v", err)
		}

		// Create sender ledger entry (debit)
		senderLedger := &entity.PointLedger{
			UserID:       req.FromUserID,
			Change:       -req.Amount,
			BalanceAfter: senderBalance - req.Amount,
			EventType:    entity.EventTypeTransferOut,
			TransferID:   &transfer.ID,
			CreatedAt:    time.Now(),
		}
		if err := tx.Create(senderLedger).Error; err != nil {
			return fmt.Errorf("failed to create sender ledger: %v", err)
		}

		// Get receiver's current balance
		receiverBalance, err := s.pointLedgerRepo.GetCurrentBalance(req.ToUserID)
		if err != nil {
			return fmt.Errorf("failed to get receiver balance: %v", err)
		}

		// Create receiver ledger entry (credit)
		receiverLedger := &entity.PointLedger{
			UserID:       req.ToUserID,
			Change:       req.Amount,
			BalanceAfter: receiverBalance + req.Amount,
			EventType:    entity.EventTypeTransferIn,
			TransferID:   &transfer.ID,
			CreatedAt:    time.Now(),
		}
		if err := tx.Create(receiverLedger).Error; err != nil {
			return fmt.Errorf("failed to create receiver ledger: %v", err)
		}

		// Update transfer status to completed
		now := time.Now()
		transfer.Status = entity.TransferStatusCompleted
		transfer.UpdatedAt = now
		transfer.CompletedAt = &now

		if err := tx.Save(transfer).Error; err != nil {
			return fmt.Errorf("failed to update transfer status: %v", err)
		}

		// Update user points
		if err := tx.Model(&entity.User{}).Where("id = ?", req.FromUserID).
			Update("points", senderBalance-req.Amount).Error; err != nil {
			return fmt.Errorf("failed to update sender points: %v", err)
		}

		if err := tx.Model(&entity.User{}).Where("id = ?", req.ToUserID).
			Update("points", receiverBalance+req.Amount).Error; err != nil {
			return fmt.Errorf("failed to update receiver points: %v", err)
		}

		return nil
	})

	if err != nil {
		// Mark transfer as failed
		transfer.Status = entity.TransferStatusFailed
		failReason := err.Error()
		transfer.FailReason = &failReason
		transfer.UpdatedAt = time.Now()
		s.transferRepo.Create(transfer) // Best effort to save failed transfer
		return nil, err
	}

	return transfer, nil
}

// GetTransferByIdempotencyKey retrieves a transfer by its idempotency key
func (s *transferService) GetTransferByIdempotencyKey(key string) (*entity.Transfer, error) {
	return s.transferRepo.GetByIdempotencyKey(key)
}

// GetTransfersByUserID retrieves transfers for a specific user with pagination
func (s *transferService) GetTransfersByUserID(userID uint, page, pageSize int) ([]*entity.Transfer, int, error) {
	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 200 {
		pageSize = 20
	}

	// Check if user exists
	_, err := s.userRepo.GetByID(userID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, 0, errors.New("user not found")
		}
		return nil, 0, fmt.Errorf("failed to fetch user: %v", err)
	}

	return s.transferRepo.GetByUserID(userID, page, pageSize)
}

// generateIdempotencyKey generates a unique idempotency key
func (s *transferService) generateIdempotencyKey() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x-%x-%x-%x-%x",
		bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16]), nil
}
