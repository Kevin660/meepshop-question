//go:generate mockgen -source=banking_interface.go -destination=mocks/mock_banking_service.go -package=mocks

package services

import "banking-system/internal/models"

// BankingServiceInterface defines the interface for banking operations
type BankingServiceInterface interface {
	CreateAccount(name string, initialBalance float64) (*models.Account, error)
	Deposit(accountID string, amount float64) error
	Withdraw(accountID string, amount float64) error
	Transfer(fromID, toID string, amount float64) error
	GetAccount(accountID string) (*models.Account, error)
	GetTransactions(accountID string) ([]models.Transaction, error)
	GetAllAccounts() []*models.Account
}
