package models

import "time"

// Account represents a bank account
type Account struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Balance float64 `json:"balance"`
}

// Transaction represents a transaction log entry
type Transaction struct {
	ID        string    `json:"id"`
	FromID    string    `json:"from_id,omitempty"`
	ToID      string    `json:"to_id,omitempty"`
	Amount    float64   `json:"amount"`
	Type      string    `json:"type"` // "deposit", "withdraw", "transfer"
	Timestamp time.Time `json:"timestamp"`
}

// CreateAccountRequest represents the request to create an account
type CreateAccountRequest struct {
	Name   string  `json:"name" binding:"required"`
	Balance float64 `json:"balance"`
}

// DepositRequest represents the request to deposit money
type DepositRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

// WithdrawRequest represents the request to withdraw money
type WithdrawRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

// TransferRequest represents the request to transfer money
type TransferRequest struct {
	ToID   string  `json:"to_id" binding:"required"`
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

// TransferResponse represents the response for transfer operations
type TransferResponse struct {
	FromAccount *Account `json:"from_account"`
	ToAccount   *Account `json:"to_account"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Message string `json:"message"`
}
