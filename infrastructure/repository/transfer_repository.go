package repository

import (
	"backend/domain/entity"

	"gorm.io/gorm"
)

// transferRepository implements entity.TransferRepository
type transferRepository struct {
	db *gorm.DB
}

// NewTransferRepository creates a new transfer repository
func NewTransferRepository(db *gorm.DB) entity.TransferRepository {
	return &transferRepository{
		db: db,
	}
}

// Create creates a new transfer
func (r *transferRepository) Create(transfer *entity.Transfer) error {
	return r.db.Create(transfer).Error
}

// GetByIdempotencyKey retrieves a transfer by idempotency key
func (r *transferRepository) GetByIdempotencyKey(key string) (*entity.Transfer, error) {
	var transfer entity.Transfer
	err := r.db.Where("idempotency_key = ?", key).First(&transfer).Error
	if err != nil {
		return nil, err
	}
	return &transfer, nil
}

// GetByUserID retrieves transfers for a specific user (both sender and receiver) with pagination
func (r *transferRepository) GetByUserID(userID uint, page, pageSize int) ([]*entity.Transfer, int, error) {
	var transfers []*entity.Transfer
	var total int64

	// Count total records
	err := r.db.Model(&entity.Transfer{}).
		Where("from_user_id = ? OR to_user_id = ?", userID, userID).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Get paginated records
	offset := (page - 1) * pageSize
	err = r.db.Where("from_user_id = ? OR to_user_id = ?", userID, userID).
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&transfers).Error

	return transfers, int(total), err
}

// pointLedgerRepository implements entity.PointLedgerRepository
type pointLedgerRepository struct {
	db *gorm.DB
}

// NewPointLedgerRepository creates a new point ledger repository
func NewPointLedgerRepository(db *gorm.DB) entity.PointLedgerRepository {
	return &pointLedgerRepository{
		db: db,
	}
}

// Create creates a new point ledger entry
func (r *pointLedgerRepository) Create(ledger *entity.PointLedger) error {
	return r.db.Create(ledger).Error
}

// GetByUserID retrieves point ledger entries for a specific user with pagination
func (r *pointLedgerRepository) GetByUserID(userID uint, page, pageSize int) ([]*entity.PointLedger, int, error) {
	var ledgers []*entity.PointLedger
	var total int64

	// Count total records
	err := r.db.Model(&entity.PointLedger{}).
		Where("user_id = ?", userID).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Get paginated records
	offset := (page - 1) * pageSize
	err = r.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&ledgers).Error

	return ledgers, int(total), err
}

// GetCurrentBalance calculates the current balance for a user
func (r *pointLedgerRepository) GetCurrentBalance(userID uint) (int, error) {
	var result struct {
		Balance int
	}

	err := r.db.Raw(`
		SELECT COALESCE(SUM(change), 0) AS balance 
		FROM point_ledger 
		WHERE user_id = ?
	`, userID).Scan(&result).Error

	return result.Balance, err
}
