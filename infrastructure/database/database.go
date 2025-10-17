package database

import (
	"backend/domain/entity"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Database configuration
type Database struct {
	DB *gorm.DB
}

// NewDatabase creates a new database connection
func NewDatabase() *Database {
	db, err := gorm.Open(sqlite.Open("users.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto migrate the schema
	err = db.AutoMigrate(&entity.User{}, &entity.Transfer{}, &entity.PointLedger{})
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// Create custom indexes for better performance
	err = createIndexes(db)
	if err != nil {
		log.Fatal("Failed to create indexes:", err)
	}

	log.Println("Database connected and migrated successfully")

	return &Database{
		DB: db,
	}
}

// createIndexes creates custom indexes for the tables
func createIndexes(db *gorm.DB) error {
	// Transfer table indexes
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_transfers_from ON transfers(from_user_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_transfers_to ON transfers(to_user_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_transfers_created ON transfers(created_at)").Error; err != nil {
		return err
	}

	// Point ledger table indexes
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_ledger_user ON point_ledger(user_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_ledger_transfer ON point_ledger(transfer_id)").Error; err != nil {
		return err
	}
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_ledger_created ON point_ledger(created_at)").Error; err != nil {
		return err
	}

	return nil
}

// Close closes the database connection
func (d *Database) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
