package handlers

import (
	"banking-system/internal/models"
	"banking-system/internal/services"
	"banking-system/pkg/response"

	"github.com/gin-gonic/gin"
)

// AccountHandler handles account-related HTTP requests
type AccountHandler struct {
	bankingService services.BankingServiceInterface
}

// NewAccountHandler creates a new account handler
func NewAccountHandler(bankingService services.BankingServiceInterface) *AccountHandler {
	return &AccountHandler{
		bankingService: bankingService,
	}
}

// CreateAccount handles account creation
func (h *AccountHandler) CreateAccount(c *gin.Context) {
	var req models.CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	account, err := h.bankingService.CreateAccount(req.Name, req.Balance)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Created(c, account)
}

// GetAccount handles getting a single account
func (h *AccountHandler) GetAccount(c *gin.Context) {
	accountID := c.Param("id")
	account, err := h.bankingService.GetAccount(accountID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, account)
}

// GetAllAccounts handles getting all accounts
func (h *AccountHandler) GetAllAccounts(c *gin.Context) {
	accounts := h.bankingService.GetAllAccounts()
	response.Success(c, gin.H{"accounts": accounts})
}

// Deposit handles money deposit
func (h *AccountHandler) Deposit(c *gin.Context) {
	accountID := c.Param("id")

	var req models.DepositRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	err := h.bankingService.Deposit(accountID, req.Amount)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	account, _ := h.bankingService.GetAccount(accountID)
	response.Success(c, account)
}

// Withdraw handles money withdrawal
func (h *AccountHandler) Withdraw(c *gin.Context) {
	accountID := c.Param("id")

	var req models.WithdrawRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	err := h.bankingService.Withdraw(accountID, req.Amount)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	account, _ := h.bankingService.GetAccount(accountID)
	response.Success(c, account)
}

// Transfer handles money transfer
func (h *AccountHandler) Transfer(c *gin.Context) {
	fromID := c.Param("id")

	var req models.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	err := h.bankingService.Transfer(fromID, req.ToID, req.Amount)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	fromAccount, _ := h.bankingService.GetAccount(fromID)
	toAccount, _ := h.bankingService.GetAccount(req.ToID)

	response.Success(c, models.TransferResponse{
		FromAccount: fromAccount,
		ToAccount:   toAccount,
	})
}

// GetTransactions handles getting transaction history
func (h *AccountHandler) GetTransactions(c *gin.Context) {
	accountID := c.Param("id")
	transactions, err := h.bankingService.GetTransactions(accountID)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, gin.H{"transactions": transactions})
}
