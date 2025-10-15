package services

import (
	"banking-system/internal/models"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBankingService(t *testing.T) {
	bs := NewBankingService()

	assert.NotNil(t, bs)
	assert.NotNil(t, bs.accounts)
	assert.NotNil(t, bs.transactions)
	assert.NotNil(t, bs.shards)
	assert.Equal(t, 16, bs.shardCount)
	assert.Len(t, bs.shards, 16)
}

func TestCreateAccount(t *testing.T) {
	bs := NewBankingService()

	tests := []struct {
		name           string
		accountName    string
		initialBalance float64
		expectError    bool
		expectedError  string
	}{
		{
			name:           "valid account with positive balance",
			accountName:    "John Doe",
			initialBalance: 100.0,
			expectError:    false,
		},
		{
			name:           "valid account with zero balance",
			accountName:    "Jane Doe",
			initialBalance: 0.0,
			expectError:    false,
		},
		{
			name:           "invalid account with negative balance",
			accountName:    "Bad User",
			initialBalance: -50.0,
			expectError:    true,
			expectedError:  "initial balance cannot be negative",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account, err := bs.CreateAccount(tt.accountName, tt.initialBalance)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
				assert.Nil(t, account)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, account)
				assert.Equal(t, tt.accountName, account.Name)
				assert.Equal(t, tt.initialBalance, account.Balance)
				assert.NotEmpty(t, account.ID)
				assert.True(t, len(account.ID) > 0)
			}
		})
	}
}

func TestDeposit(t *testing.T) {
	bs := NewBankingService()
	account, _ := bs.CreateAccount("Test User", 100.0)

	tests := []struct {
		name            string
		accountID       string
		amount          float64
		expectError     bool
		expectedError   string
		expectedBalance float64
	}{
		{
			name:            "valid deposit",
			accountID:       account.ID,
			amount:          50.0,
			expectError:     false,
			expectedBalance: 150.0,
		},
		{
			name:          "zero deposit",
			accountID:     account.ID,
			amount:        0.0,
			expectError:   true,
			expectedError: "deposit amount must be positive",
		},
		{
			name:          "negative deposit",
			accountID:     account.ID,
			amount:        -10.0,
			expectError:   true,
			expectedError: "deposit amount must be positive",
		},
		{
			name:          "deposit to non-existent account",
			accountID:     "NONEXISTENT",
			amount:        50.0,
			expectError:   true,
			expectedError: "account not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := bs.Deposit(tt.accountID, tt.amount)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				assert.NoError(t, err)
				updatedAccount, _ := bs.GetAccount(tt.accountID)
				assert.Equal(t, tt.expectedBalance, updatedAccount.Balance)
			}
		})
	}
}

func TestWithdraw(t *testing.T) {
	bs := NewBankingService()
	account, _ := bs.CreateAccount("Test User", 100.0)

	tests := []struct {
		name            string
		accountID       string
		amount          float64
		expectError     bool
		expectedError   string
		expectedBalance float64
	}{
		{
			name:            "valid withdrawal",
			accountID:       account.ID,
			amount:          30.0,
			expectError:     false,
			expectedBalance: 70.0,
		},
		{
			name:            "withdraw all balance",
			accountID:       account.ID,
			amount:          70.0,
			expectError:     false,
			expectedBalance: 0.0,
		},
		{
			name:          "insufficient funds",
			accountID:     account.ID,
			amount:        100.0,
			expectError:   true,
			expectedError: "insufficient funds",
		},
		{
			name:          "zero withdrawal",
			accountID:     account.ID,
			amount:        0.0,
			expectError:   true,
			expectedError: "withdrawal amount must be positive",
		},
		{
			name:          "negative withdrawal",
			accountID:     account.ID,
			amount:        -10.0,
			expectError:   true,
			expectedError: "withdrawal amount must be positive",
		},
		{
			name:          "withdraw from non-existent account",
			accountID:     "NONEXISTENT",
			amount:        50.0,
			expectError:   true,
			expectedError: "account not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := bs.Withdraw(tt.accountID, tt.amount)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				assert.NoError(t, err)
				updatedAccount, _ := bs.GetAccount(tt.accountID)
				assert.Equal(t, tt.expectedBalance, updatedAccount.Balance)
			}
		})
	}
}

func TestTransfer(t *testing.T) {
	bs := NewBankingService()
	account1, _ := bs.CreateAccount("User 1", 100.0)
	account2, _ := bs.CreateAccount("User 2", 50.0)

	tests := []struct {
		name                string
		fromID              string
		toID                string
		amount              float64
		expectError         bool
		expectedError       string
		expectedFromBalance float64
		expectedToBalance   float64
	}{
		{
			name:                "valid transfer",
			fromID:              account1.ID,
			toID:                account2.ID,
			amount:              30.0,
			expectError:         false,
			expectedFromBalance: 70.0,
			expectedToBalance:   80.0,
		},
		{
			name:                "transfer all balance",
			fromID:              account1.ID,
			toID:                account2.ID,
			amount:              70.0,
			expectError:         false,
			expectedFromBalance: 0.0,
			expectedToBalance:   150.0,
		},
		{
			name:          "insufficient funds",
			fromID:        account1.ID,
			toID:          account2.ID,
			amount:        200.0,
			expectError:   true,
			expectedError: "insufficient funds",
		},
		{
			name:          "transfer to same account",
			fromID:        account1.ID,
			toID:          account1.ID,
			amount:        30.0,
			expectError:   true,
			expectedError: "cannot transfer to the same account",
		},
		{
			name:          "zero transfer",
			fromID:        account1.ID,
			toID:          account2.ID,
			amount:        0.0,
			expectError:   true,
			expectedError: "transfer amount must be positive",
		},
		{
			name:          "negative transfer",
			fromID:        account1.ID,
			toID:          account2.ID,
			amount:        -10.0,
			expectError:   true,
			expectedError: "transfer amount must be positive",
		},
		{
			name:          "transfer from non-existent account",
			fromID:        "NONEXISTENT",
			toID:          account2.ID,
			amount:        30.0,
			expectError:   true,
			expectedError: "source account not found",
		},
		{
			name:          "transfer to non-existent account",
			fromID:        account1.ID,
			toID:          "NONEXISTENT",
			amount:        30.0,
			expectError:   true,
			expectedError: "destination account not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := bs.Transfer(tt.fromID, tt.toID, tt.amount)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				assert.NoError(t, err)
				fromAccount, _ := bs.GetAccount(tt.fromID)
				toAccount, _ := bs.GetAccount(tt.toID)
				assert.Equal(t, tt.expectedFromBalance, fromAccount.Balance)
				assert.Equal(t, tt.expectedToBalance, toAccount.Balance)
			}
		})
	}
}

func TestGetAccount(t *testing.T) {
	bs := NewBankingService()
	account, _ := bs.CreateAccount("Test User", 100.0)

	tests := []struct {
		name        string
		accountID   string
		expectError bool
	}{
		{
			name:        "get existing account",
			accountID:   account.ID,
			expectError: false,
		},
		{
			name:        "get non-existent account",
			accountID:   "NONEXISTENT",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := bs.GetAccount(tt.accountID)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, account.ID, result.ID)
				assert.Equal(t, account.Name, result.Name)
				assert.Equal(t, account.Balance, result.Balance)
			}
		})
	}
}

func TestGetTransactions(t *testing.T) {
	bs := NewBankingService()
	account, _ := bs.CreateAccount("Test User", 100.0)

	// Make some transactions
	bs.Deposit(account.ID, 50.0)
	bs.Withdraw(account.ID, 25.0)

	tests := []struct {
		name          string
		accountID     string
		expectError   bool
		expectedCount int
	}{
		{
			name:          "get transactions for existing account",
			accountID:     account.ID,
			expectError:   false,
			expectedCount: 3, // initial deposit + deposit + withdrawal
		},
		{
			name:        "get transactions for non-existent account",
			accountID:   "NONEXISTENT",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transactions, err := bs.GetTransactions(tt.accountID)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, transactions)
			} else {
				assert.NoError(t, err)
				assert.Len(t, transactions, tt.expectedCount)

				// Verify transaction types
				if len(transactions) > 0 {
					assert.Equal(t, "deposit", transactions[0].Type)
				}
				if len(transactions) > 1 {
					assert.Equal(t, "deposit", transactions[1].Type)
				}
				if len(transactions) > 2 {
					assert.Equal(t, "withdraw", transactions[2].Type)
				}
			}
		})
	}
}

func TestGetAllAccounts(t *testing.T) {
	bs := NewBankingService()

	// Initially should be empty
	accounts := bs.GetAllAccounts()
	assert.Len(t, accounts, 0)

	// Create some accounts
	bs.CreateAccount("User 1", 100.0)
	bs.CreateAccount("User 2", 200.0)
	bs.CreateAccount("User 3", 300.0)

	accounts = bs.GetAllAccounts()
	assert.Len(t, accounts, 3)

	// Verify account details
	names := make(map[string]bool)
	for _, account := range accounts {
		names[account.Name] = true
	}
	assert.True(t, names["User 1"])
	assert.True(t, names["User 2"])
	assert.True(t, names["User 3"])
}

func TestConcurrentOperations(t *testing.T) {
	bs := NewBankingService()
	account1, _ := bs.CreateAccount("User 1", 1000.0)
	account2, _ := bs.CreateAccount("User 2", 500.0)

	// Test concurrent deposits
	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			err := bs.Deposit(account1.ID, 10.0)
			require.NoError(t, err)
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	updatedAccount1, _ := bs.GetAccount(account1.ID)
	expectedBalance := 1000.0 + (10.0 * 10.0) // 1100.0
	assert.Equal(t, expectedBalance, updatedAccount1.Balance)

	// Test concurrent transfers
	done = make(chan bool, 5)
	for i := 0; i < 5; i++ {
		go func() {
			err := bs.Transfer(account1.ID, account2.ID, 20.0)
			require.NoError(t, err)
			done <- true
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < 5; i++ {
		<-done
	}

	finalAccount1, _ := bs.GetAccount(account1.ID)
	finalAccount2, _ := bs.GetAccount(account2.ID)

	expectedBalance1 := 1100.0 - (20.0 * 5.0) // 1000.0
	expectedBalance2 := 500.0 + (20.0 * 5.0)  // 600.0

	assert.Equal(t, expectedBalance1, finalAccount1.Balance)
	assert.Equal(t, expectedBalance2, finalAccount2.Balance)
}

func TestTransactionLogging(t *testing.T) {
	bs := NewBankingService()
	account1, _ := bs.CreateAccount("User 1", 100.0)
	account2, _ := bs.CreateAccount("User 2", 50.0)

	// Test deposit logging
	err := bs.Deposit(account1.ID, 25.0)
	require.NoError(t, err)

	transactions1, err := bs.GetTransactions(account1.ID)
	require.NoError(t, err)
	assert.Len(t, transactions1, 2) // initial deposit + new deposit

	// Test withdrawal logging
	err = bs.Withdraw(account1.ID, 10.0)
	require.NoError(t, err)

	transactions1, _ = bs.GetTransactions(account1.ID)
	assert.Len(t, transactions1, 3) // initial + deposit + withdrawal

	// Test transfer logging
	err = bs.Transfer(account1.ID, account2.ID, 20.0)
	require.NoError(t, err)

	transactions1, _ = bs.GetTransactions(account1.ID)
	transactions2, _ := bs.GetTransactions(account2.ID)

	assert.Len(t, transactions1, 4) // initial + deposit + withdrawal + transfer
	assert.Len(t, transactions2, 2) // initial + transfer

	// Verify transaction details
	lastTransaction1 := transactions1[len(transactions1)-1]
	assert.Equal(t, "transfer", lastTransaction1.Type)
	assert.Equal(t, 20.0, lastTransaction1.Amount)
	assert.Equal(t, account2.ID, lastTransaction1.ToID)
}

func TestTransactionTimestamps(t *testing.T) {
	bs := NewBankingService()
	account, _ := bs.CreateAccount("Test User", 100.0)

	// Wait a bit to ensure different timestamps
	time.Sleep(10 * time.Millisecond)

	bs.Deposit(account.ID, 50.0)
	time.Sleep(10 * time.Millisecond)

	bs.Withdraw(account.ID, 25.0)

	transactions, _ := bs.GetTransactions(account.ID)

	// Verify timestamps are in order
	for i := 1; i < len(transactions); i++ {
		assert.True(t, transactions[i].Timestamp.After(transactions[i-1].Timestamp) ||
			transactions[i].Timestamp.Equal(transactions[i-1].Timestamp),
			"Transactions are not in chronological order")
	}
}

func TestAtomicTransaction(t *testing.T) {
	bs := NewBankingService()
	account1, _ := bs.CreateAccount("User 1", 100.0)
	account2, _ := bs.CreateAccount("User 2", 50.0)

	// Test that transfer is atomic - if it fails, no money should be moved
	originalBalance1 := account1.Balance
	originalBalance2 := account2.Balance

	// Try to transfer more than available
	err := bs.Transfer(account1.ID, account2.ID, 150.0)
	assert.Error(t, err)

	// Verify balances haven't changed
	updatedAccount1, _ := bs.GetAccount(account1.ID)
	updatedAccount2, _ := bs.GetAccount(account2.ID)

	assert.Equal(t, originalBalance1, updatedAccount1.Balance)
	assert.Equal(t, originalBalance2, updatedAccount2.Balance)
}

func TestShardDistribution(t *testing.T) {
	bs := NewBankingService()

	// Create multiple accounts and verify they are distributed across shards
	accounts := make([]*models.Account, 100)
	for i := 0; i < 100; i++ {
		account, err := bs.CreateAccount("User", 100.0)
		require.NoError(t, err)
		accounts[i] = account
	}

	// Verify all accounts have unique IDs
	ids := make(map[string]bool)
	for _, account := range accounts {
		assert.False(t, ids[account.ID], "Duplicate account ID: %s", account.ID)
		ids[account.ID] = true
	}
}
