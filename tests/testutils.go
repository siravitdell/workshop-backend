package testutils

import (
	"fmt"
	"os"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"backend/domain/entity"
)

// TestDatabase provides a test database instance for unit and integration tests.
// It uses in-memory SQLite for fast, isolated test execution.
type TestDatabase struct {
	DB *gorm.DB
}

// NewTestDatabase creates a new in-memory SQLite database for testing.
// The database is automatically migrated with all required tables.
//
// Returns:
//   - *TestDatabase: configured test database instance
//   - error: nil on success, error if database setup fails
func NewTestDatabase() (*TestDatabase, error) {
	// Create in-memory SQLite database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent), // Suppress logs during tests
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create test database: %w", err)
	}

	// Auto-migrate all entities
	if err := db.AutoMigrate(
		&entity.User{},
		&entity.Transfer{},
		&entity.PointLedger{},
	); err != nil {
		return nil, fmt.Errorf("failed to migrate test database: %w", err)
	}

	return &TestDatabase{DB: db}, nil
}

// Close closes the test database connection.
// This should be called in test cleanup to prevent resource leaks.
func (td *TestDatabase) Close() error {
	sqlDB, err := td.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Clean removes all data from test database tables.
// This is useful for test isolation between test cases.
func (td *TestDatabase) Clean() error {
	// Delete data in correct order to avoid foreign key constraints
	tables := []string{"point_ledger", "transfers", "users"}

	for _, table := range tables {
		if err := td.DB.Exec(fmt.Sprintf("DELETE FROM %s", table)).Error; err != nil {
			return fmt.Errorf("failed to clean table %s: %w", table, err)
		}
		// Reset auto-increment sequences
		if err := td.DB.Exec(fmt.Sprintf("DELETE FROM sqlite_sequence WHERE name='%s'", table)).Error; err != nil {
			// Ignore error if sqlite_sequence doesn't exist
		}
	}

	return nil
}

// SeedUsers creates test user fixtures in the database.
// Returns the created users for use in tests.
func (td *TestDatabase) SeedUsers() ([]*entity.User, error) {
	users := []*entity.User{
		{
			FirstName:       "John",
			LastName:        "Doe",
			Phone:           "+66812345678",
			Email:           "john.doe@example.com",
			MembershipDate:  time.Now().AddDate(0, -6, 0),
			MembershipLevel: "GOLD",
			Points:          1000,
			MemberID:        "MEMBER001",
		},
		{
			FirstName:       "Jane",
			LastName:        "Smith",
			Phone:           "+66812345679",
			Email:           "jane.smith@example.com",
			MembershipDate:  time.Now().AddDate(0, -3, 0),
			MembershipLevel: "SILVER",
			Points:          500,
			MemberID:        "MEMBER002",
		},
		{
			FirstName:       "Bob",
			LastName:        "Johnson",
			Phone:           "+66812345680",
			Email:           "bob.johnson@example.com",
			MembershipDate:  time.Now().AddDate(0, -12, 0),
			MembershipLevel: "PLATINUM",
			Points:          2000,
			MemberID:        "MEMBER003",
		},
	}

	for _, user := range users {
		if err := td.DB.Create(user).Error; err != nil {
			return nil, fmt.Errorf("failed to seed user %s: %w", user.Email, err)
		}
	}

	return users, nil
}

// SeedTransfers creates test transfer fixtures in the database.
// Requires users to exist in the database first.
func (td *TestDatabase) SeedTransfers(users []*entity.User) ([]*entity.Transfer, error) {
	if len(users) < 2 {
		return nil, fmt.Errorf("need at least 2 users to create transfers")
	}

	transfers := []*entity.Transfer{
		{
			FromUserID:     users[0].ID,
			ToUserID:       users[1].ID,
			Amount:         100,
			Status:         entity.TransferStatusCompleted,
			IdempotencyKey: "test-transfer-001",
			CompletedAt:    timePtr(time.Now().Add(-1 * time.Hour)),
		},
		{
			FromUserID:     users[1].ID,
			ToUserID:       users[2].ID,
			Amount:         200,
			Status:         entity.TransferStatusCompleted,
			IdempotencyKey: "test-transfer-002",
			CompletedAt:    timePtr(time.Now().Add(-30 * time.Minute)),
		},
		{
			FromUserID:     users[0].ID,
			ToUserID:       users[2].ID,
			Amount:         50,
			Status:         entity.TransferStatusPending,
			IdempotencyKey: "test-transfer-003",
		},
	}

	for _, transfer := range transfers {
		if err := td.DB.Create(transfer).Error; err != nil {
			return nil, fmt.Errorf("failed to seed transfer %s: %w", transfer.IdempotencyKey, err)
		}
	}

	return transfers, nil
}

// SeedPointLedger creates test point ledger fixtures in the database.
// This should be called after seeding users and transfers.
func (td *TestDatabase) SeedPointLedger(users []*entity.User, transfers []*entity.Transfer) ([]*entity.PointLedger, error) {
	entries := []*entity.PointLedger{
		// Initial points for users
		{
			UserID:       users[0].ID,
			Change:       1000,
			BalanceAfter: 1000,
			EventType:    entity.EventTypeEarn,
			Reference:    stringPtr("initial-points"),
		},
		{
			UserID:       users[1].ID,
			Change:       500,
			BalanceAfter: 500,
			EventType:    entity.EventTypeEarn,
			Reference:    stringPtr("initial-points"),
		},
		{
			UserID:       users[2].ID,
			Change:       2000,
			BalanceAfter: 2000,
			EventType:    entity.EventTypeEarn,
			Reference:    stringPtr("initial-points"),
		},
	}

	// Add ledger entries for completed transfers
	if len(transfers) > 0 && transfers[0].Status == entity.TransferStatusCompleted {
		// Transfer 1: User 0 -> User 1 (100 points)
		entries = append(entries,
			&entity.PointLedger{
				UserID:       users[0].ID,
				Change:       -100,
				BalanceAfter: 900,
				EventType:    entity.EventTypeTransferOut,
				TransferID:   &transfers[0].ID,
			},
			&entity.PointLedger{
				UserID:       users[1].ID,
				Change:       100,
				BalanceAfter: 600,
				EventType:    entity.EventTypeTransferIn,
				TransferID:   &transfers[0].ID,
			},
		)
	}

	if len(transfers) > 1 && transfers[1].Status == entity.TransferStatusCompleted {
		// Transfer 2: User 1 -> User 2 (200 points)
		entries = append(entries,
			&entity.PointLedger{
				UserID:       users[1].ID,
				Change:       -200,
				BalanceAfter: 400,
				EventType:    entity.EventTypeTransferOut,
				TransferID:   &transfers[1].ID,
			},
			&entity.PointLedger{
				UserID:       users[2].ID,
				Change:       200,
				BalanceAfter: 2200,
				EventType:    entity.EventTypeTransferIn,
				TransferID:   &transfers[1].ID,
			},
		)
	}

	for _, entry := range entries {
		if err := td.DB.Create(entry).Error; err != nil {
			return nil, fmt.Errorf("failed to seed point ledger entry: %w", err)
		}
	}

	return entries, nil
}

// SetupTestSuite sets up a complete test database with all fixtures.
// Returns all created entities for use in tests.
func (td *TestDatabase) SetupTestSuite() (*TestSuite, error) {
	users, err := td.SeedUsers()
	if err != nil {
		return nil, err
	}

	transfers, err := td.SeedTransfers(users)
	if err != nil {
		return nil, err
	}

	ledgerEntries, err := td.SeedPointLedger(users, transfers)
	if err != nil {
		return nil, err
	}

	return &TestSuite{
		Users:         users,
		Transfers:     transfers,
		LedgerEntries: ledgerEntries,
	}, nil
}

// TestSuite holds all test fixtures for a complete test setup.
type TestSuite struct {
	Users         []*entity.User
	Transfers     []*entity.Transfer
	LedgerEntries []*entity.PointLedger
}

// Helper functions

// timePtr returns a pointer to the given time value.
func timePtr(t time.Time) *time.Time {
	return &t
}

// stringPtr returns a pointer to the given string value.
func stringPtr(s string) *string {
	return &s
}

// TestMain provides a template for test main functions with proper setup and teardown.
func TestMain(m *testing.M) {
	// Setup code here
	code := m.Run()
	// Teardown code here
	os.Exit(code)
}

// AssertNoError is a helper function to assert that an error is nil.
// If the error is not nil, it fails the test with a descriptive message.
func AssertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

// AssertError is a helper function to assert that an error is not nil.
// If the error is nil, it fails the test.
func AssertError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}

// AssertEqual is a helper function to assert that two values are equal.
func AssertEqual(t *testing.T, expected, actual interface{}) {
	t.Helper()
	if expected != actual {
		t.Fatalf("expected %v, got %v", expected, actual)
	}
}

// AssertNotEqual is a helper function to assert that two values are not equal.
func AssertNotEqual(t *testing.T, expected, actual interface{}) {
	t.Helper()
	if expected == actual {
		t.Fatalf("expected values to be different, but both were %v", expected)
	}
}

// AssertGreaterThan is a helper function to assert that actual > expected.
func AssertGreaterThan(t *testing.T, actual, expected int) {
	t.Helper()
	if actual <= expected {
		t.Fatalf("expected %d to be greater than %d", actual, expected)
	}
}

// AssertLengthEqual is a helper function to assert slice/array lengths.
func AssertLengthEqual(t *testing.T, expected int, slice interface{}) {
	t.Helper()
	switch s := slice.(type) {
	case []interface{}:
		if len(s) != expected {
			t.Fatalf("expected length %d, got %d", expected, len(s))
		}
	case []*entity.User:
		if len(s) != expected {
			t.Fatalf("expected length %d, got %d", expected, len(s))
		}
	case []*entity.Transfer:
		if len(s) != expected {
			t.Fatalf("expected length %d, got %d", expected, len(s))
		}
	case []*entity.PointLedger:
		if len(s) != expected {
			t.Fatalf("expected length %d, got %d", expected, len(s))
		}
	default:
		t.Fatalf("unsupported type for length assertion: %T", slice)
	}
}
