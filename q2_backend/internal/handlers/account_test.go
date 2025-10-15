package handlers

import (
	"banking-system/internal/models"
	"banking-system/internal/services/mocks"
	"banking-system/internal/testutils"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
	"go.uber.org/mock/gomock"
)

// AccountHandlerTestSuite 使用 testify + uber-go/mock 的測試套件
type AccountHandlerTestSuite struct {
	suite.Suite
	ctrl        *gomock.Controller
	mockService *mocks.MockBankingServiceInterface
	handler     *AccountHandler
	router      *gin.Engine
	httpHelper  *testutils.HTTPTestHelper
}

// SetupSuite 設置測試套件
func (suite *AccountHandlerTestSuite) SetupSuite() {
	gin.SetMode(gin.TestMode)
}

// SetupTest 每個測試前的設置
func (suite *AccountHandlerTestSuite) SetupTest() {
	suite.ctrl = gomock.NewController(suite.T())
	suite.mockService = mocks.NewMockBankingServiceInterface(suite.ctrl)
	suite.handler = NewAccountHandler(suite.mockService)
	suite.router = suite.setupRouter()
	suite.httpHelper = testutils.NewHTTPTestHelper(suite.router, "")
}

// TearDownTest 每個測試後的清理
func (suite *AccountHandlerTestSuite) TearDownTest() {
	suite.ctrl.Finish()
}

// setupRouter 設置路由
func (suite *AccountHandlerTestSuite) setupRouter() *gin.Engine {
	r := gin.Default()

	// 添加中間件
	r.Use(func(c *gin.Context) {
		c.Set("handler", suite.handler)
		c.Next()
	})

	// API routes
	api := r.Group("/api/v1")
	{
		api.POST("/accounts", suite.handler.CreateAccount)
		api.GET("/accounts", suite.handler.GetAllAccounts)
		api.GET("/accounts/:id", suite.handler.GetAccount)
		api.POST("/accounts/:id/deposit", suite.handler.Deposit)
		api.POST("/accounts/:id/withdraw", suite.handler.Withdraw)
		api.POST("/accounts/:id/transfer", suite.handler.Transfer)
		api.GET("/accounts/:id/transactions", suite.handler.GetTransactions)
	}

	return r
}

// TestAccountHandlerSuite 運行測試套件
func TestAccountHandlerSuite(t *testing.T) {
	suite.Run(t, new(AccountHandlerTestSuite))
}

// TestCreateAccount 測試創建帳戶
func (suite *AccountHandlerTestSuite) TestCreateAccount() {
	tests := []struct {
		name           string
		requestBody    *models.CreateAccountRequest
		mockSetup      func()
		expectedStatus int
		expectError    bool
	}{
		{
			name:        "successful account creation",
			requestBody: &models.CreateAccountRequest{Name: "Test User", Balance: 100.0},
			mockSetup: func() {
				account := &models.Account{
					ID:      "ACC000001",
					Name:    "Test User",
					Balance: 100.0,
				}
				suite.mockService.EXPECT().
					CreateAccount("Test User", 100.0).
					Return(account, nil).
					Times(1)
			},
			expectedStatus: http.StatusCreated,
			expectError:    false,
		},
		{
			name: "negative balance error",
			requestBody: &models.CreateAccountRequest{
				Name:    "Bad User",
				Balance: -50.0,
			},
			mockSetup: func() {
				suite.mockService.EXPECT().
					CreateAccount("Bad User", -50.0).
					Return(nil, assert.AnError).
					Times(1)
			},
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
		{
			name: "missing name field",
			requestBody: &models.CreateAccountRequest{
				Balance: 100.0,
			},
			mockSetup: func() {
				// No mock setup needed for validation error
			},
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			// Setup mock expectations
			tt.mockSetup()

			// Perform request
			w := suite.httpHelper.PerformRequest("POST", "/api/v1/accounts", tt.requestBody)

			// Assert response
			suite.Equal(tt.expectedStatus, w.Code)

			if tt.expectError {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				suite.False(response["success"].(bool))
				suite.NotEmpty(response["error"])
			} else {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				suite.True(response["success"].(bool))
				suite.NotNil(response["data"])
			}
		})
	}
}

// TestGetAccount 測試獲取帳戶
func (suite *AccountHandlerTestSuite) TestGetAccount() {
	tests := []struct {
		name           string
		accountID      string
		mockSetup      func()
		expectedStatus int
		expectError    bool
	}{
		{
			name:      "successful get account",
			accountID: "ACC000001",
			mockSetup: func() {
				account := &models.Account{
					ID:      "ACC000001",
					Name:    "John Doe",
					Balance: 100.0,
				}
				suite.mockService.EXPECT().
					GetAccount("ACC000001").
					Return(account, nil).
					Times(1)
			},
			expectedStatus: http.StatusOK,
			expectError:    false,
		},
		{
			name:      "account not found",
			accountID: "NONEXISTENT",
			mockSetup: func() {
				suite.mockService.EXPECT().
					GetAccount("NONEXISTENT").
					Return(nil, assert.AnError).
					Times(1)
			},
			expectedStatus: http.StatusNotFound,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			// Setup mock expectations
			tt.mockSetup()

			// Perform request
			w := suite.httpHelper.PerformRequest("GET", "/api/v1/accounts/"+tt.accountID, nil)

			// Assert response
			suite.Equal(tt.expectedStatus, w.Code)

			if tt.expectError {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				suite.False(response["success"].(bool))
				suite.NotEmpty(response["error"])
			} else {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				suite.True(response["success"].(bool))
				suite.NotNil(response["data"])
			}
		})
	}
}

// TestDeposit 測試存款
func (suite *AccountHandlerTestSuite) TestDeposit() {
	tests := []struct {
		name           string
		accountID      string
		requestBody    *models.DepositRequest
		mockSetup      func()
		expectedStatus int
		expectError    bool
	}{
		{
			name:        "successful deposit",
			accountID:   "ACC000001",
			requestBody: &models.DepositRequest{Amount: 50.0},
			mockSetup: func() {
				suite.mockService.EXPECT().
					Deposit("ACC000001", 50.0).
					Return(nil).
					Times(1)

				account := &models.Account{
					ID:      "ACC000001",
					Name:    "Test User",
					Balance: 150.0,
				}
				suite.mockService.EXPECT().
					GetAccount("ACC000001").
					Return(account, nil).
					Times(1)
			},
			expectedStatus: http.StatusOK,
			expectError:    false,
		},
		{
			name:      "deposit error",
			accountID: "ACC000001",
			requestBody: &models.DepositRequest{
				Amount: -10.0,
			},
			mockSetup: func() {
				// No mock setup needed for validation error
			},
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			// Setup mock expectations
			tt.mockSetup()

			// Perform request
			w := suite.httpHelper.PerformRequest("POST", "/api/v1/accounts/"+tt.accountID+"/deposit", tt.requestBody)

			// Assert response
			suite.Equal(tt.expectedStatus, w.Code)

			if tt.expectError {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				suite.False(response["success"].(bool))
				suite.NotEmpty(response["error"])
			} else {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				suite.True(response["success"].(bool))
				suite.NotNil(response["data"])
			}
		})
	}
}

// TestWithdraw 測試提款
func (suite *AccountHandlerTestSuite) TestWithdraw() {
	tests := []struct {
		name           string
		accountID      string
		requestBody    *models.WithdrawRequest
		mockSetup      func()
		expectedStatus int
		expectError    bool
	}{
		{
			name:        "successful withdrawal",
			accountID:   "ACC000001",
			requestBody: &models.WithdrawRequest{Amount: 25.0},
			mockSetup: func() {
				suite.mockService.EXPECT().
					Withdraw("ACC000001", 25.0).
					Return(nil).
					Times(1)

				account := &models.Account{
					ID:      "ACC000001",
					Name:    "Test User",
					Balance: 75.0,
				}
				suite.mockService.EXPECT().
					GetAccount("ACC000001").
					Return(account, nil).
					Times(1)
			},
			expectedStatus: http.StatusOK,
			expectError:    false,
		},
		{
			name:      "insufficient funds",
			accountID: "ACC000001",
			requestBody: &models.WithdrawRequest{
				Amount: 200.0,
			},
			mockSetup: func() {
				suite.mockService.EXPECT().
					Withdraw("ACC000001", 200.0).
					Return(assert.AnError).
					Times(1)
			},
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			// Setup mock expectations
			tt.mockSetup()

			// Perform request
			w := suite.httpHelper.PerformRequest("POST", "/api/v1/accounts/"+tt.accountID+"/withdraw", tt.requestBody)

			// Assert response
			suite.Equal(tt.expectedStatus, w.Code)

			if tt.expectError {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				suite.False(response["success"].(bool))
				suite.NotEmpty(response["error"])
			} else {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				suite.True(response["success"].(bool))
				suite.NotNil(response["data"])
			}
		})
	}
}

// TestTransfer 測試轉帳
func (suite *AccountHandlerTestSuite) TestTransfer() {
	tests := []struct {
		name           string
		fromID         string
		requestBody    *models.TransferRequest
		mockSetup      func()
		expectedStatus int
		expectError    bool
	}{
		{
			name:        "successful transfer",
			fromID:      "ACC000001",
			requestBody: &models.TransferRequest{ToID: "ACC000002", Amount: 30.0},
			mockSetup: func() {
				suite.mockService.EXPECT().
					Transfer("ACC000001", "ACC000002", 30.0).
					Return(nil).
					Times(1)

				fromAccount := &models.Account{
					ID:      "ACC000001",
					Name:    "From User",
					Balance: 70.0,
				}
				toAccount := &models.Account{
					ID:      "ACC000002",
					Name:    "To User",
					Balance: 130.0,
				}
				suite.mockService.EXPECT().
					GetAccount("ACC000001").
					Return(fromAccount, nil).
					Times(1)
				suite.mockService.EXPECT().
					GetAccount("ACC000002").
					Return(toAccount, nil).
					Times(1)
			},
			expectedStatus: http.StatusOK,
			expectError:    false,
		},
		{
			name:   "transfer error",
			fromID: "ACC000001",
			requestBody: &models.TransferRequest{
				ToID:   "ACC000002",
				Amount: 1000.0,
			},
			mockSetup: func() {
				suite.mockService.EXPECT().
					Transfer("ACC000001", "ACC000002", 1000.0).
					Return(assert.AnError).
					Times(1)
			},
			expectedStatus: http.StatusBadRequest,
			expectError:    true,
		},
	}

	for _, tt := range tests {
		suite.Run(tt.name, func() {
			// Setup mock expectations
			tt.mockSetup()

			// Perform request
			w := suite.httpHelper.PerformRequest("POST", "/api/v1/accounts/"+tt.fromID+"/transfer", tt.requestBody)

			// Assert response
			suite.Equal(tt.expectedStatus, w.Code)

			if tt.expectError {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				suite.False(response["success"].(bool))
				suite.NotEmpty(response["error"])
			} else {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				suite.True(response["success"].(bool))
				suite.NotNil(response["data"])
			}
		})
	}
}
