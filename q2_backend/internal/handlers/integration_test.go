package handlers

import (
	"banking-system/internal/models"
	"banking-system/internal/services"
	"banking-system/internal/testutils"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/suite"
)

// BankingIntegrationTestSuite 銀行系統整合測試套件
type BankingIntegrationTestSuite struct {
	suite.Suite
	server     *httptest.Server
	router     *gin.Engine
	service    *services.BankingService
	baseURL    string
	httpHelper *testutils.HTTPTestHelper
}

// SetupSuite 設置整合測試套件
func (suite *BankingIntegrationTestSuite) SetupSuite() {
	gin.SetMode(gin.TestMode)

	// 初始化服務
	suite.service = services.NewBankingService()

	// 設置路由
	suite.router = gin.Default()
	SetupRoutes(suite.router, suite.service)

	// 啟動測試服務器
	suite.server = httptest.NewServer(suite.router)
	suite.baseURL = suite.server.URL
	suite.httpHelper = testutils.NewHTTPTestHelper(suite.router, suite.baseURL)
}

// TearDownSuite 清理整合測試套件
func (suite *BankingIntegrationTestSuite) TearDownSuite() {
	suite.server.Close()
}

// createTestAccount 創建測試帳戶
func (suite *BankingIntegrationTestSuite) createTestAccount(name string, balance float64) *models.Account {
	request := map[string]interface{}{
		"name":    name,
		"balance": balance,
	}

	w := suite.httpHelper.PerformRequest("POST", "/api/v1/accounts", request)
	suite.httpHelper.AssertSuccessResponse(suite.T(), w, http.StatusCreated)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	accountData := response["data"].(map[string]interface{})
	account := &models.Account{
		ID:      accountData["id"].(string),
		Name:    accountData["name"].(string),
		Balance: accountData["balance"].(float64),
	}

	return account
}

// getAccount 獲取帳戶信息
func (suite *BankingIntegrationTestSuite) getAccount(accountID string) *models.Account {
	w := suite.httpHelper.PerformRequest("GET", "/api/v1/accounts/"+accountID, nil)
	suite.httpHelper.AssertSuccessResponse(suite.T(), w, http.StatusOK)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	accountData := response["data"].(map[string]interface{})
	account := &models.Account{
		ID:      accountData["id"].(string),
		Name:    accountData["name"].(string),
		Balance: accountData["balance"].(float64),
	}

	return account
}

// depositToAccount 存款到帳戶
func (suite *BankingIntegrationTestSuite) depositToAccount(accountID string, amount float64) {
	request := map[string]interface{}{
		"amount": amount,
	}

	w := suite.httpHelper.PerformRequest("POST", "/api/v1/accounts/"+accountID+"/deposit", request)
	suite.httpHelper.AssertSuccessResponse(suite.T(), w, http.StatusOK)
}

// withdrawFromAccount 從帳戶提款
func (suite *BankingIntegrationTestSuite) withdrawFromAccount(accountID string, amount float64) {
	request := map[string]interface{}{
		"amount": amount,
	}

	w := suite.httpHelper.PerformRequest("POST", "/api/v1/accounts/"+accountID+"/withdraw", request)
	suite.httpHelper.AssertSuccessResponse(suite.T(), w, http.StatusOK)
}

// transferBetweenAccounts 帳戶間轉帳
func (suite *BankingIntegrationTestSuite) transferBetweenAccounts(fromID, toID string, amount float64) {
	request := map[string]interface{}{
		"to_id":  toID,
		"amount": amount,
	}

	w := suite.httpHelper.PerformRequest("POST", "/api/v1/accounts/"+fromID+"/transfer", request)
	suite.httpHelper.AssertSuccessResponse(suite.T(), w, http.StatusOK)
}

// TestBankingIntegrationSuite 運行銀行整合測試套件
func TestBankingIntegrationSuite(t *testing.T) {
	suite.Run(t, new(BankingIntegrationTestSuite))
}

// TestCompleteBankingWorkflow 測試完整的銀行工作流程
func (suite *BankingIntegrationTestSuite) TestCompleteBankingWorkflow() {
	// 1. 創建多個帳戶
	suite.Run("Create Multiple Accounts", func() {
		account1 := suite.createTestAccount("Alice", 1000.0)
		account2 := suite.createTestAccount("Bob", 500.0)
		account3 := suite.createTestAccount("Charlie", 200.0)

		suite.Equal("Alice", account1.Name)
		suite.Equal(1000.0, account1.Balance)
		suite.Equal("Bob", account2.Name)
		suite.Equal(500.0, account2.Balance)
		suite.Equal("Charlie", account3.Name)
		suite.Equal(200.0, account3.Balance)
	})

	// 2. 測試存款操作
	suite.Run("Deposit Operations", func() {
		// 獲取第一個帳戶（Alice）
		accounts := suite.getAllAccounts()
		account1 := accounts[0] // Alice

		// 存款 200
		suite.depositToAccount(account1.ID, 200.0)
		updatedAccount := suite.getAccount(account1.ID)
		suite.Equal(1200.0, updatedAccount.Balance)

		// 再次存款 100
		suite.depositToAccount(account1.ID, 100.0)
		updatedAccount = suite.getAccount(account1.ID)
		suite.Equal(1300.0, updatedAccount.Balance)
	})

	// 3. 測試提款操作
	suite.Run("Withdraw Operations", func() {
		accounts := suite.getAllAccounts()
		account1 := accounts[0] // Alice

		// 提款 300
		suite.withdrawFromAccount(account1.ID, 300.0)
		updatedAccount := suite.getAccount(account1.ID)
		suite.Equal(1000.0, updatedAccount.Balance)

		// 再次提款 200
		suite.withdrawFromAccount(account1.ID, 200.0)
		updatedAccount = suite.getAccount(account1.ID)
		suite.Equal(800.0, updatedAccount.Balance)
	})

	// 4. 測試轉帳操作
	suite.Run("Transfer Operations", func() {
		accounts := suite.getAllAccounts()
		account1 := accounts[0] // Alice
		account2 := accounts[1] // Bob

		// 從 Alice 轉帳 100 給 Bob
		suite.transferBetweenAccounts(account1.ID, account2.ID, 100.0)

		// 驗證轉帳後的餘額
		updatedAccount1 := suite.getAccount(account1.ID)
		updatedAccount2 := suite.getAccount(account2.ID)

		suite.Equal(700.0, updatedAccount1.Balance) // 800 - 100
		suite.Equal(600.0, updatedAccount2.Balance) // 500 + 100
	})
}

// getAllAccounts 獲取所有帳戶
func (suite *BankingIntegrationTestSuite) getAllAccounts() []*models.Account {
	w := suite.httpHelper.PerformRequest("GET", "/api/v1/accounts", nil)
	suite.httpHelper.AssertSuccessResponse(suite.T(), w, http.StatusOK)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	// 處理實際的響應格式：{"success": true, "data": {"accounts": [...]}}
	dataMap := response["data"].(map[string]interface{})
	accountsData := dataMap["accounts"]

	if accountsData == nil {
		return []*models.Account{}
	}

	accountsArray := accountsData.([]interface{})
	accounts := make([]*models.Account, len(accountsArray))

	for i, accountData := range accountsArray {
		data := accountData.(map[string]interface{})
		account := &models.Account{
			ID:      data["id"].(string),
			Name:    data["name"].(string),
			Balance: data["balance"].(float64),
		}
		accounts[i] = account
	}

	return accounts
}

// TestErrorHandling 測試錯誤處理
func (suite *BankingIntegrationTestSuite) TestErrorHandling() {
	suite.Run("Invalid Account Operations", func() {
		// 測試不存在的帳戶
		w := suite.httpHelper.PerformRequest("GET", "/api/v1/accounts/NONEXISTENT", nil)
		suite.httpHelper.AssertErrorResponse(suite.T(), w, http.StatusNotFound)

		// 測試不存在的帳戶存款（返回 400 因為帳戶不存在）
		request := map[string]interface{}{"amount": 100.0}
		w = suite.httpHelper.PerformRequest("POST", "/api/v1/accounts/NONEXISTENT/deposit", request)
		suite.httpHelper.AssertErrorResponse(suite.T(), w, http.StatusBadRequest)

		// 測試不存在的帳戶提款（返回 400 因為帳戶不存在）
		w = suite.httpHelper.PerformRequest("POST", "/api/v1/accounts/NONEXISTENT/withdraw", request)
		suite.httpHelper.AssertErrorResponse(suite.T(), w, http.StatusBadRequest)
	})

	suite.Run("Invalid Request Data", func() {
		// 測試負數餘額創建帳戶
		request := map[string]interface{}{
			"name":    "Bad User",
			"balance": -100.0,
		}
		w := suite.httpHelper.PerformRequest("POST", "/api/v1/accounts", request)
		suite.httpHelper.AssertErrorResponse(suite.T(), w, http.StatusBadRequest)

		// 測試缺少名稱
		request = map[string]interface{}{
			"balance": 100.0,
		}
		w = suite.httpHelper.PerformRequest("POST", "/api/v1/accounts", request)
		suite.httpHelper.AssertErrorResponse(suite.T(), w, http.StatusBadRequest)
	})

	suite.Run("Insufficient Funds", func() {
		// 創建一個帳戶
		account := suite.createTestAccount("Poor User", 50.0)

		// 嘗試提款超過餘額
		request := map[string]interface{}{"amount": 100.0}
		w := suite.httpHelper.PerformRequest("POST", "/api/v1/accounts/"+account.ID+"/withdraw", request)
		suite.httpHelper.AssertErrorResponse(suite.T(), w, http.StatusBadRequest)

		// 嘗試轉帳超過餘額
		anotherAccount := suite.createTestAccount("Rich User", 1000.0)
		request = map[string]interface{}{
			"to_id":  anotherAccount.ID,
			"amount": 100.0,
		}
		w = suite.httpHelper.PerformRequest("POST", "/api/v1/accounts/"+account.ID+"/transfer", request)
		suite.httpHelper.AssertErrorResponse(suite.T(), w, http.StatusBadRequest)
	})
}

// TestConcurrentOperations 測試並發操作
func (suite *BankingIntegrationTestSuite) TestConcurrentOperations() {
	suite.Run("Concurrent Deposits", func() {
		account := suite.createTestAccount("Concurrent User", 1000.0)

		// 模擬並發存款
		done := make(chan bool, 10)

		for i := 0; i < 10; i++ {
			go func(amount float64) {
				suite.depositToAccount(account.ID, amount)
				done <- true
			}(10.0)
		}

		// 等待所有存款完成
		for i := 0; i < 10; i++ {
			<-done
		}

		// 驗證最終餘額
		updatedAccount := suite.getAccount(account.ID)
		suite.Equal(1100.0, updatedAccount.Balance) // 1000 + 10*10
	})

	suite.Run("Concurrent Transfers", func() {
		account1 := suite.createTestAccount("Sender", 1000.0)
		account2 := suite.createTestAccount("Receiver", 500.0)

		// 模擬並發轉帳
		done := make(chan bool, 5)

		for i := 0; i < 5; i++ {
			go func(amount float64) {
				suite.transferBetweenAccounts(account1.ID, account2.ID, amount)
				done <- true
			}(20.0)
		}

		// 等待所有轉帳完成
		for i := 0; i < 5; i++ {
			<-done
		}

		// 驗證最終餘額
		updatedAccount1 := suite.getAccount(account1.ID)
		updatedAccount2 := suite.getAccount(account2.ID)

		suite.Equal(900.0, updatedAccount1.Balance) // 1000 - 5*20
		suite.Equal(600.0, updatedAccount2.Balance) // 500 + 5*20
	})
}

// TestDataConsistency 測試數據一致性
func (suite *BankingIntegrationTestSuite) TestDataConsistency() {
	suite.Run("Account Balance Consistency", func() {
		// 創建帳戶
		account := suite.createTestAccount("Consistency User", 1000.0)

		// 執行一系列操作
		suite.depositToAccount(account.ID, 200.0)    // +200 = 1200
		suite.withdrawFromAccount(account.ID, 100.0) // -100 = 1100
		suite.depositToAccount(account.ID, 50.0)     // +50 = 1150

		// 驗證餘額一致性
		updatedAccount := suite.getAccount(account.ID)
		suite.Equal(1150.0, updatedAccount.Balance)
	})

	suite.Run("Transfer Balance Consistency", func() {
		account1 := suite.createTestAccount("User1", 1000.0)
		account2 := suite.createTestAccount("User2", 500.0)

		// 執行轉帳
		suite.transferBetweenAccounts(account1.ID, account2.ID, 200.0)

		// 驗證兩個帳戶的餘額總和保持不變
		updatedAccount1 := suite.getAccount(account1.ID)
		updatedAccount2 := suite.getAccount(account2.ID)

		totalBalance := updatedAccount1.Balance + updatedAccount2.Balance
		suite.Equal(1500.0, totalBalance) // 1000 + 500 = 1500
	})
}
