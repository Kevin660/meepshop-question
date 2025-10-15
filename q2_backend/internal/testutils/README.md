# Test Utils

這個包提供了測試的共用工具，避免在測試文件中重複定義相同的功能。

## HTTPTestHelper

提供 HTTP 測試的共用方法，包括：

### 主要方法

- `PerformRequest(method, path, body)` - 執行 HTTP 請求
- `AssertSuccessResponse(t, w, expectedStatus)` - 斷言成功響應
- `AssertErrorResponse(t, w, expectedStatus)` - 斷言錯誤響應
- `AssertResponseData(t, w, expectedStatus)` - 斷言響應數據並返回數據
- `AssertResponseArray(t, w, expectedStatus)` - 斷言響應數組數據

### 使用方式

```go
// 在測試套件中初始化
httpHelper := testutils.NewHTTPTestHelper(router, baseURL)

// 執行請求
w := httpHelper.PerformRequest("POST", "/api/v1/accounts", requestBody)

// 斷言響應
httpHelper.AssertSuccessResponse(t, w, http.StatusCreated)
```

### 優點

1. **避免重複代碼**: 不再需要在每個測試文件中重複定義 `performRequest` 等方法
2. **統一接口**: 所有測試使用相同的 HTTP 測試接口
3. **易於維護**: 如果需要修改 HTTP 測試邏輯，只需要在一個地方修改
4. **類型安全**: 提供強類型的斷言方法

## 重構前後對比

### 重構前
```go
// 在 account_test.go 中
func (suite *AccountHandlerTestSuite) performRequest(method, url string, body interface{}) *httptest.ResponseRecorder {
    // 重複的實現...
}

// 在 integration_test.go 中
func (suite *BankingIntegrationTestSuite) performRequest(method, path string, body interface{}) *httptest.ResponseRecorder {
    // 相同的實現...
}
```

### 重構後
```go
// 在 account_test.go 中
func (suite *AccountHandlerTestSuite) performRequest(method, url string, body interface{}) *httptest.ResponseRecorder {
    return suite.httpHelper.PerformRequest(method, url, body)
}

// 在 integration_test.go 中
func (suite *BankingIntegrationTestSuite) performRequest(method, path string, body interface{}) *httptest.ResponseRecorder {
    return suite.httpHelper.PerformRequest(method, path, body)
}
```

## 設計原則

- **DRY (Don't Repeat Yourself)**: 避免重複代碼
- **Single Responsibility**: 每個方法只負責一個功能
- **Composition over Inheritance**: 通過組合而非繼承來重用功能
