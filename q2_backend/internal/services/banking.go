package services

import (
	"fmt"
	"hash/fnv"
	"sync"
	"time"

	"banking-system/internal/models"
)

// BankingService handles all banking operations
type BankingService struct {
	accounts     map[string]*models.Account
	transactions map[string][]models.Transaction
	shards       []*Shard
	shardCount   int
	nextID       int
	nextIDMutex  sync.Mutex // 只用於保護 nextID 的生成
}

// Shard represents a shard with its own lock
type Shard struct {
	mutex sync.RWMutex
}

// NewBankingService creates a new banking service with sharded locks
func NewBankingService() *BankingService {
	shardCount := 16
	shards := make([]*Shard, shardCount)
	for i := 0; i < shardCount; i++ {
		shards[i] = &Shard{}
	}

	return &BankingService{
		accounts:     make(map[string]*models.Account),
		transactions: make(map[string][]models.Transaction),
		shards:       shards,
		shardCount:   shardCount,
	}
}

// getShard returns the shard for a given account ID
func (bs *BankingService) getShard(accountID string) *Shard {
	shardIndex := bs.getShardIndex(accountID)
	return bs.shards[shardIndex]
}

// lockShards locks multiple shards in a consistent order to prevent deadlocks
func (bs *BankingService) lockShards(accountIDs ...string) []*Shard {
	// use map to avoid locking the same shard multiple times
	shardMap := make(map[int]*Shard)
	for _, accountID := range accountIDs {
		// calculate shard index
		shardIndex := bs.getShardIndex(accountID)
		shardMap[shardIndex] = bs.shards[shardIndex]
	}

	// sort shards by index to prevent deadlocks
	var shards []*Shard
	for i := 0; i < bs.shardCount; i++ {
		if shard, exists := shardMap[i]; exists {
			shards = append(shards, shard)
		}
	}

	// lock all shards
	for _, shard := range shards {
		shard.mutex.Lock()
	}

	return shards
}

// getShardIndex returns the shard index for a given account ID
func (bs *BankingService) getShardIndex(accountID string) int {
	h := fnv.New32a()
	h.Write([]byte(accountID))
	return int(h.Sum32()) % bs.shardCount
}

// unlockShards unlocks multiple shards
func (bs *BankingService) unlockShards(shards []*Shard) {
	for _, shard := range shards {
		shard.mutex.Unlock()
	}
}

// CreateAccount creates a new account
func (bs *BankingService) CreateAccount(name string, initialBalance float64) (*models.Account, error) {
	if initialBalance < 0 {
		return nil, fmt.Errorf("initial balance cannot be negative")
	}

	// generate unique account ID
	bs.nextIDMutex.Lock()
	accountID := fmt.Sprintf("ACC%06d", bs.nextID)
	bs.nextID++
	bs.nextIDMutex.Unlock()

	account := &models.Account{
		ID:      accountID,
		Name:    name,
		Balance: initialBalance,
	}

	// get corresponding shard and lock
	shard := bs.getShard(accountID)
	shard.mutex.Lock()
	defer shard.mutex.Unlock()

	bs.accounts[accountID] = account
	bs.transactions[accountID] = []models.Transaction{}

	// Log initial deposit if balance > 0
	if initialBalance > 0 {
		transaction := models.Transaction{
			ID:        fmt.Sprintf("TXN%06d", len(bs.transactions[accountID])+1),
			Amount:    initialBalance,
			Type:      "deposit",
			Timestamp: time.Now(),
		}
		bs.transactions[accountID] = append(bs.transactions[accountID], transaction)
	}

	return account, nil
}

// Deposit adds money to an account
func (bs *BankingService) Deposit(accountID string, amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be positive")
	}

	// get corresponding shard and lock
	shard := bs.getShard(accountID)
	shard.mutex.Lock()
	defer shard.mutex.Unlock()

	account, exists := bs.accounts[accountID]
	if !exists {
		return fmt.Errorf("account not found")
	}

	account.Balance += amount

	// Log transaction
	transaction := models.Transaction{
		ID:        fmt.Sprintf("TXN%06d", len(bs.transactions[accountID])+1),
		Amount:    amount,
		Type:      "deposit",
		Timestamp: time.Now(),
	}
	bs.transactions[accountID] = append(bs.transactions[accountID], transaction)

	return nil
}

// Withdraw removes money from an account
func (bs *BankingService) Withdraw(accountID string, amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdrawal amount must be positive")
	}

	// get corresponding shard and lock
	shard := bs.getShard(accountID)
	shard.mutex.Lock()
	defer shard.mutex.Unlock()

	account, exists := bs.accounts[accountID]
	if !exists {
		return fmt.Errorf("account not found")
	}

	if account.Balance < amount {
		return fmt.Errorf("insufficient funds")
	}

	account.Balance -= amount

	// Log transaction
	transaction := models.Transaction{
		ID:        fmt.Sprintf("TXN%06d", len(bs.transactions[accountID])+1),
		Amount:    amount,
		Type:      "withdraw",
		Timestamp: time.Now(),
	}
	bs.transactions[accountID] = append(bs.transactions[accountID], transaction)

	return nil
}

// Transfer moves money between accounts atomically
func (bs *BankingService) Transfer(fromID, toID string, amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("transfer amount must be positive")
	}

	// if the same account, return error
	if fromID == toID {
		return fmt.Errorf("cannot transfer to the same account")
	}

	// lock related shards to prevent deadlocks
	shards := bs.lockShards(fromID, toID)
	defer bs.unlockShards(shards)

	fromAccount, exists := bs.accounts[fromID]
	if !exists {
		return fmt.Errorf("source account not found")
	}

	toAccount, exists := bs.accounts[toID]
	if !exists {
		return fmt.Errorf("destination account not found")
	}

	if fromAccount.Balance < amount {
		return fmt.Errorf("insufficient funds")
	}

	// Perform atomic transfer
	fromAccount.Balance -= amount
	toAccount.Balance += amount

	// Log transactions for both accounts
	transactionID := fmt.Sprintf("TXN%06d", time.Now().UnixNano()%1000000)

	// From account transaction
	fromTransaction := models.Transaction{
		ID:        transactionID,
		FromID:    fromID,
		ToID:      toID,
		Amount:    amount,
		Type:      "transfer",
		Timestamp: time.Now(),
	}
	bs.transactions[fromID] = append(bs.transactions[fromID], fromTransaction)

	// To account transaction
	toTransaction := models.Transaction{
		ID:        transactionID,
		FromID:    fromID,
		ToID:      toID,
		Amount:    amount,
		Type:      "transfer",
		Timestamp: time.Now(),
	}
	bs.transactions[toID] = append(bs.transactions[toID], toTransaction)

	return nil
}

// GetAccount retrieves an account by ID
func (bs *BankingService) GetAccount(accountID string) (*models.Account, error) {
	shard := bs.getShard(accountID)
	shard.mutex.RLock()
	defer shard.mutex.RUnlock()

	account, exists := bs.accounts[accountID]
	if !exists {
		return nil, fmt.Errorf("account not found")
	}

	return account, nil
}

// GetTransactions retrieves transaction history for an account
func (bs *BankingService) GetTransactions(accountID string) ([]models.Transaction, error) {
	shard := bs.getShard(accountID)
	shard.mutex.RLock()
	defer shard.mutex.RUnlock()

	transactions, exists := bs.transactions[accountID]
	if !exists {
		return nil, fmt.Errorf("account not found")
	}

	return transactions, nil
}

// GetAllAccounts retrieves all accounts
func (bs *BankingService) GetAllAccounts() []*models.Account {
	var allAccounts []*models.Account

	// lock all shards to get the complete account list
	for _, shard := range bs.shards {
		shard.mutex.RLock()
	}

	// get all accounts
	for _, account := range bs.accounts {
		allAccounts = append(allAccounts, account)
	}

	// unlock all shards
	for _, shard := range bs.shards {
		shard.mutex.RUnlock()
	}

	return allAccounts
}
