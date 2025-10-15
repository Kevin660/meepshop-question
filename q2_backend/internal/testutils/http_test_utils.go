package testutils

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// HTTPTestHelper 提供 HTTP 測試的共用方法
type HTTPTestHelper struct {
	router  *gin.Engine
	baseURL string
}

// NewHTTPTestHelper 創建 HTTP 測試輔助工具
func NewHTTPTestHelper(router *gin.Engine, baseURL string) *HTTPTestHelper {
	return &HTTPTestHelper{
		router:  router,
		baseURL: baseURL,
	}
}

// PerformRequest 執行 HTTP 請求
func (h *HTTPTestHelper) PerformRequest(method, path string, body interface{}) *httptest.ResponseRecorder {
	var jsonBody []byte
	if body != nil {
		jsonBody, _ = json.Marshal(body)
	}

	req, _ := http.NewRequest(method, h.baseURL+path, bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	h.router.ServeHTTP(w, req)
	return w
}

// AssertSuccessResponse 斷言成功響應
func (h *HTTPTestHelper) AssertSuccessResponse(t assert.TestingT, w *httptest.ResponseRecorder, expectedStatus int) {
	assert.Equal(t, expectedStatus, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool), "Expected success=true, got %v", response["success"])
	assert.NotNil(t, response["data"])
}

// AssertErrorResponse 斷言錯誤響應
func (h *HTTPTestHelper) AssertErrorResponse(t assert.TestingT, w *httptest.ResponseRecorder, expectedStatus int) {
	assert.Equal(t, expectedStatus, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.False(t, response["success"].(bool), "Expected success=false, got %v", response["success"])
	assert.NotEmpty(t, response["error"])
}

// AssertResponseData 斷言響應數據
func (h *HTTPTestHelper) AssertResponseData(t assert.TestingT, w *httptest.ResponseRecorder, expectedStatus int) map[string]interface{} {
	assert.Equal(t, expectedStatus, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool), "Expected success=true, got %v", response["success"])
	assert.NotNil(t, response["data"])

	return response["data"].(map[string]interface{})
}

// AssertResponseArray 斷言響應數組數據
func (h *HTTPTestHelper) AssertResponseArray(t assert.TestingT, w *httptest.ResponseRecorder, expectedStatus int) []interface{} {
	assert.Equal(t, expectedStatus, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)
	assert.True(t, response["success"].(bool), "Expected success=true, got %v", response["success"])
	assert.NotNil(t, response["data"])

	// 處理可能的數據格式
	data := response["data"]
	if dataMap, ok := data.(map[string]interface{}); ok {
		// 如果是 {"accounts": [...]} 格式
		if accounts, exists := dataMap["accounts"]; exists {
			if accountsArray, ok := accounts.([]interface{}); ok {
				return accountsArray
			}
		}
	}

	// 如果是直接的數組格式
	if dataArray, ok := data.([]interface{}); ok {
		return dataArray
	}

	assert.Fail(t, "Expected array data in response")
	return nil
}
