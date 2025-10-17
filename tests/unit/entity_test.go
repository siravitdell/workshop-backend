package unit

import (
	"testing"

	"backend/domain/entity"
	testutils "backend/tests"
)

// TestUser_GetFullName tests the User.GetFullName method.
func TestUser_GetFullName(t *testing.T) {
	tests := []struct {
		name      string
		user      entity.User
		expected  string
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
		{
			name: "empty last name",
			user: entity.User{
				FirstName: "John",
				LastName:  "",
			},
			expected: "John ",
		},
		{
			name: "both names empty",
			user: entity.User{
				FirstName: "",
				LastName:  "",
			},
			expected: " ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.user.GetFullName()
			testutils.AssertEqual(t, tt.expected, result)
		})
	}
}

// TestUser_IsValidMembershipLevel tests the User.IsValidMembershipLevel method.
func TestUser_IsValidMembershipLevel(t *testing.T) {
	user := entity.User{}

	tests := []struct {
		name     string
		level    string
		expected bool
	}{
		{
			name:     "valid SILVER level",
			level:    "SILVER",
			expected: true,
		},
		{
			name:     "valid GOLD level",
			level:    "GOLD",
			expected: true,
		},
		{
			name:     "valid PLATINUM level",
			level:    "PLATINUM",
			expected: true,
		},
		{
			name:     "invalid lowercase level",
			level:    "gold",
			expected: false,
		},
		{
			name:     "invalid random level",
			level:    "DIAMOND",
			expected: false,
		},
		{
			name:     "empty level",
			level:    "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := user.IsValidMembershipLevel(tt.level)
			testutils.AssertEqual(t, tt.expected, result)
		})
	}
}

// TestUser_CanTransferPoints tests the User.CanTransferPoints method.
func TestUser_CanTransferPoints(t *testing.T) {
	tests := []struct {
		name     string
		points   int
		amount   int
		expected bool
	}{
		{
			name:     "sufficient points",
			points:   1000,
			amount:   500,
			expected: true,
		},
		{
			name:     "exact points",
			points:   1000,
			amount:   1000,
			expected: true,
		},
		{
			name:     "insufficient points",
			points:   1000,
			amount:   1500,
			expected: false,
		},
		{
			name:     "zero points, positive amount",
			points:   0,
			amount:   100,
			expected: false,
		},
		{
			name:     "positive points, zero amount",
			points:   1000,
			amount:   0,
			expected: false,
		},
		{
			name:     "positive points, negative amount",
			points:   1000,
			amount:   -100,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := entity.User{Points: tt.points}
			result := user.CanTransferPoints(tt.amount)
			testutils.AssertEqual(t, tt.expected, result)
		})
	}
}

// TestTransfer_IsCompleted tests the Transfer.IsCompleted method.
func TestTransfer_IsCompleted(t *testing.T) {
	tests := []struct {
		name     string
		status   entity.TransferStatus
		expected bool
	}{
		{
			name:     "completed status",
			status:   entity.TransferStatusCompleted,
			expected: true,
		},
		{
			name:     "pending status",
			status:   entity.TransferStatusPending,
			expected: false,
		},
		{
			name:     "processing status",
			status:   entity.TransferStatusProcessing,
			expected: false,
		},
		{
			name:     "failed status",
			status:   entity.TransferStatusFailed,
			expected: false,
		},
		{
			name:     "cancelled status",
			status:   entity.TransferStatusCancelled,
			expected: false,
		},
		{
			name:     "reversed status",
			status:   entity.TransferStatusReversed,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transfer := entity.Transfer{Status: tt.status}
			result := transfer.IsCompleted()
			testutils.AssertEqual(t, tt.expected, result)
		})
	}
}

// TestTransfer_IsFailed tests the Transfer.IsFailed method.
func TestTransfer_IsFailed(t *testing.T) {
	tests := []struct {
		name     string
		status   entity.TransferStatus
		expected bool
	}{
		{
			name:     "failed status",
			status:   entity.TransferStatusFailed,
			expected: true,
		},
		{
			name:     "completed status",
			status:   entity.TransferStatusCompleted,
			expected: false,
		},
		{
			name:     "pending status",
			status:   entity.TransferStatusPending,
			expected: false,
		},
		{
			name:     "processing status",
			status:   entity.TransferStatusProcessing,
			expected: false,
		},
		{
			name:     "cancelled status",
			status:   entity.TransferStatusCancelled,
			expected: false,
		},
		{
			name:     "reversed status",
			status:   entity.TransferStatusReversed,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transfer := entity.Transfer{Status: tt.status}
			result := transfer.IsFailed()
			testutils.AssertEqual(t, tt.expected, result)
		})
	}
}

// TestTransfer_CanBeReversed tests the Transfer.CanBeReversed method.
func TestTransfer_CanBeReversed(t *testing.T) {
	tests := []struct {
		name     string
		status   entity.TransferStatus
		expected bool
	}{
		{
			name:     "completed status can be reversed",
			status:   entity.TransferStatusCompleted,
			expected: true,
		},
		{
			name:     "pending status cannot be reversed",
			status:   entity.TransferStatusPending,
			expected: false,
		},
		{
			name:     "processing status cannot be reversed",
			status:   entity.TransferStatusProcessing,
			expected: false,
		},
		{
			name:     "failed status cannot be reversed",
			status:   entity.TransferStatusFailed,
			expected: false,
		},
		{
			name:     "cancelled status cannot be reversed",
			status:   entity.TransferStatusCancelled,
			expected: false,
		},
		{
			name:     "already reversed status cannot be reversed again",
			status:   entity.TransferStatusReversed,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transfer := entity.Transfer{Status: tt.status}
			result := transfer.CanBeReversed()
			testutils.AssertEqual(t, tt.expected, result)
		})
	}
}

// TestPointLedger_IsCredit tests the PointLedger.IsCredit method.
func TestPointLedger_IsCredit(t *testing.T) {
	tests := []struct {
		name     string
		change   int
		expected bool
	}{
		{
			name:     "positive change is credit",
			change:   100,
			expected: true,
		},
		{
			name:     "negative change is not credit",
			change:   -100,
			expected: false,
		},
		{
			name:     "zero change is not credit",
			change:   0,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ledger := entity.PointLedger{Change: tt.change}
			result := ledger.IsCredit()
			testutils.AssertEqual(t, tt.expected, result)
		})
	}
}

// TestPointLedger_IsDebit tests the PointLedger.IsDebit method.
func TestPointLedger_IsDebit(t *testing.T) {
	tests := []struct {
		name     string
		change   int
		expected bool
	}{
		{
			name:     "negative change is debit",
			change:   -100,
			expected: true,
		},
		{
			name:     "positive change is not debit",
			change:   100,
			expected: false,
		},
		{
			name:     "zero change is not debit",
			change:   0,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ledger := entity.PointLedger{Change: tt.change}
			result := ledger.IsDebit()
			testutils.AssertEqual(t, tt.expected, result)
		})
	}
}

// TestTransferCreateRequest_IsValid tests the TransferCreateRequest.IsValid method.
func TestTransferCreateRequest_IsValid(t *testing.T) {
	tests := []struct {
		name        string
		request     entity.TransferCreateRequest
		expectValid bool
		expectError bool
	}{
		{
			name: "valid request",
			request: entity.TransferCreateRequest{
				FromUserID: 1,
				ToUserID:   2,
				Amount:     100,
			},
			expectValid: true,
			expectError: false,
		},
		{
			name: "same user transfer",
			request: entity.TransferCreateRequest{
				FromUserID: 1,
				ToUserID:   1,
				Amount:     100,
			},
			expectValid: false,
			expectError: true,
		},
		{
			name: "zero amount",
			request: entity.TransferCreateRequest{
				FromUserID: 1,
				ToUserID:   2,
				Amount:     0,
			},
			expectValid: false,
			expectError: true,
		},
		{
			name: "negative amount",
			request: entity.TransferCreateRequest{
				FromUserID: 1,
				ToUserID:   2,
				Amount:     -100,
			},
			expectValid: false,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			valid, err := tt.request.IsValid()
			
			testutils.AssertEqual(t, tt.expectValid, valid)
			
			if tt.expectError {
				testutils.AssertError(t, err)
			} else {
				testutils.AssertNoError(t, err)
			}
		})
	}
}

// TestTransferListQuery_GetOffset tests the TransferListQuery.GetOffset method.
func TestTransferListQuery_GetOffset(t *testing.T) {
	tests := []struct {
		name     string
		page     int
		pageSize int
		expected int
	}{
		{
			name:     "first page",
			page:     1,
			pageSize: 10,
			expected: 0,
		},
		{
			name:     "second page",
			page:     2,
			pageSize: 10,
			expected: 10,
		},
		{
			name:     "third page with different page size",
			page:     3,
			pageSize: 20,
			expected: 40,
		},
		{
			name:     "zero page defaults to first page",
			page:     0,
			pageSize: 10,
			expected: 0,
		},
		{
			name:     "negative page defaults to first page",
			page:     -1,
			pageSize: 10,
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query := entity.TransferListQuery{
				Page:     tt.page,
				PageSize: tt.pageSize,
			}
			result := query.GetOffset()
			testutils.AssertEqual(t, tt.expected, result)
		})
	}
}

// TestTransferListQuery_GetLimit tests the TransferListQuery.GetLimit method.
func TestTransferListQuery_GetLimit(t *testing.T) {
	tests := []struct {
		name     string
		pageSize int
		expected int
	}{
		{
			name:     "valid page size",
			pageSize: 10,
			expected: 10,
		},
		{
			name:     "zero page size defaults to 20",
			pageSize: 0,
			expected: 20,
		},
		{
			name:     "negative page size defaults to 20",
			pageSize: -1,
			expected: 20,
		},
		{
			name:     "page size over limit caps at 200",
			pageSize: 300,
			expected: 200,
		},
		{
			name:     "page size at limit",
			pageSize: 200,
			expected: 200,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query := entity.TransferListQuery{
				PageSize: tt.pageSize,
			}
			result := query.GetLimit()
			testutils.AssertEqual(t, tt.expected, result)
		})
	}
}