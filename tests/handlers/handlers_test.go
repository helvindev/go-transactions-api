package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-transactions-api/handlers"
	"go-transactions-api/models"
	"go-transactions-api/services"
	"go-transactions-api/utils"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) Register(req *models.RegisterRequest) (*models.UserResponse, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.UserResponse), args.Error(1)
}

func (m *MockUserService) Login(req *models.LoginRequest) (map[string]string, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]string), args.Error(1)
}

func (m *MockUserService) TopUp(userID string, req *models.TopUpRequest) (*models.TopUpResponse, error) {
	args := m.Called(userID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.TopUpResponse), args.Error(1)
}

func (m *MockUserService) Pay(userID string, req *models.PayRequest) (*models.PayResponse, error) {
	args := m.Called(userID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.PayResponse), args.Error(1)
}

func (m *MockUserService) Transfer(userID string, req *models.TransferRequest) (*models.TransferResponse, error) {
	args := m.Called(userID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.TransferResponse), args.Error(1)
}

func (m *MockUserService) GetTransactions(userID string) ([]models.TransactionItem, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.TransactionItem), args.Error(1)
}

func (m *MockUserService) UpdateProfile(userID string, req *models.UpdateProfileRequest) (*models.UserResponse, error) {
	args := m.Called(userID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.UserResponse), args.Error(1)
}

func setupTestRouter(mockService services.UserService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := handlers.NewUserHandler(mockService)

	router.POST("/register", handler.Register)
	router.POST("/login", handler.Login)

	protected := router.Group("/")
	protected.Use(func(c *gin.Context) {
		c.Set("user_id", "test-user-id")
		c.Next()
	})
	{
		protected.POST("/topup", handler.TopUp)
		protected.POST("/pay", handler.Pay)
		protected.POST("/transfer", handler.Transfer)
		protected.GET("/transactions", handler.Transactions)
		protected.PUT("/profile", handler.UpdateProfile)
	}

	return router
}

func TestUserHandler_Register(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockUserService)
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name: "Success Register",
			requestBody: models.RegisterRequest{
				FirstName:   "John",
				LastName:    "Doe",
				PhoneNumber: "08123456789",
				Address:     "Jl. Test No. 1",
				PIN:         "123456",
			},
			mockSetup: func(m *MockUserService) {
				m.On("Register", mock.AnythingOfType("*models.RegisterRequest")).Return(&models.UserResponse{
					UserID:      "test-user-id",
					FirstName:   "John",
					LastName:    "Doe",
					PhoneNumber: "08123456789",
					Address:     "Jl. Test No. 1",
					CreatedDate: "2024-01-01 00:00:00",
				}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"status": "SUCCESS",
				"result": map[string]interface{}{
					"user_id":      "test-user-id",
					"first_name":   "John",
					"last_name":    "Doe",
					"phone_number": "08123456789",
					"address":      "Jl. Test No. 1",
					"created_date": "2024-01-01 00:00:00",
				},
			},
		},
		{
			name:        "Invalid JSON",
			requestBody: "invalid json",
			mockSetup: func(m *MockUserService) {
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"status":  "FAILED",
				"message": utils.ErrInvalidRequest,
			},
		},
		{
			name: "Service Error",
			requestBody: models.RegisterRequest{
				FirstName:   "John",
				LastName:    "Doe",
				PhoneNumber: "08123456789",
				Address:     "Jl. Test No. 1",
				PIN:         "123456",
			},
			mockSetup: func(m *MockUserService) {
				m.On("Register", mock.AnythingOfType("*models.RegisterRequest")).Return(nil, utils.NewCustomError("User already exists", 400))
			},
			expectedStatus: 400,
			expectedBody: map[string]interface{}{
				"status":  "FAILED",
				"message": "User already exists",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockUserService)
			tt.mockSetup(mockService)

			router := setupTestRouter(mockService)

			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)
			assert.Equal(t, tt.expectedBody["status"], response["status"])

			if tt.expectedStatus == http.StatusOK {
				result := response["result"].(map[string]interface{})
				expectedResult := tt.expectedBody["result"].(map[string]interface{})
				assert.Equal(t, expectedResult["user_id"], result["user_id"])
				assert.Equal(t, expectedResult["first_name"], result["first_name"])
			} else {
				assert.Equal(t, tt.expectedBody["message"], response["message"])
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_Login(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockUserService)
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name: "Success Login",
			requestBody: models.LoginRequest{
				PhoneNumber: "08123456789",
				PIN:         "123456",
			},
			mockSetup: func(m *MockUserService) {
				m.On("Login", mock.AnythingOfType("*models.LoginRequest")).Return(map[string]string{
					"access_token":  "access-token-123",
					"refresh_token": "refresh-token-456",
				}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"status": "SUCCESS",
				"result": map[string]interface{}{
					"access_token":  "access-token-123",
					"refresh_token": "refresh-token-456",
				},
			},
		},
		{
			name:        "Invalid JSON",
			requestBody: "invalid json",
			mockSetup: func(m *MockUserService) {
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"status":  "FAILED",
				"message": utils.ErrInvalidRequest,
			},
		},
		{
			name: "Invalid Credentials",
			requestBody: models.LoginRequest{
				PhoneNumber: "08123456789",
				PIN:         "wrong-pin",
			},
			mockSetup: func(m *MockUserService) {
				m.On("Login", mock.AnythingOfType("*models.LoginRequest")).Return(nil, utils.NewCustomError("Invalid credentials", 401))
			},
			expectedStatus: 401,
			expectedBody: map[string]interface{}{
				"status":  "FAILED",
				"message": "Invalid credentials",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockUserService)
			tt.mockSetup(mockService)

			router := setupTestRouter(mockService)

			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)
			assert.Equal(t, tt.expectedBody["status"], response["status"])

			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_TopUp(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockUserService)
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name: "Success TopUp",
			requestBody: models.TopUpRequest{
				Amount: 50000,
			},
			mockSetup: func(m *MockUserService) {
				m.On("TopUp", "test-user-id", mock.AnythingOfType("*models.TopUpRequest")).Return(&models.TopUpResponse{
					TopUpID:       "topup-123",
					AmountTopUp:   50000,
					BalanceBefore: 100000,
					BalanceAfter:  150000,
					CreatedDate:   "2024-01-01 00:00:00",
				}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"status": "SUCCESS",
				"result": map[string]interface{}{
					"top_up_id":      "topup-123",
					"amount_top_up":  float64(50000),
					"balance_before": float64(100000),
					"balance_after":  float64(150000),
					"created_date":   "2024-01-01 00:00:00",
				},
			},
		},
		{
			name:        "Invalid JSON",
			requestBody: "invalid json",
			mockSetup: func(m *MockUserService) {
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"status":  "FAILED",
				"message": utils.ErrInvalidRequest,
			},
		},
		{
			name: "Service Error",
			requestBody: models.TopUpRequest{
				Amount: 50000,
			},
			mockSetup: func(m *MockUserService) {
				m.On("TopUp", "test-user-id", mock.AnythingOfType("*models.TopUpRequest")).Return(nil, utils.NewCustomError("Invalid amount", 400))
			},
			expectedStatus: 400,
			expectedBody: map[string]interface{}{
				"status":  "FAILED",
				"message": "Invalid amount",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockUserService)
			tt.mockSetup(mockService)

			router := setupTestRouter(mockService)

			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/topup", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)
			assert.Equal(t, tt.expectedBody["status"], response["status"])

			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_Pay(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockUserService)
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name: "Success Pay",
			requestBody: models.PayRequest{
				Amount:  25000,
				Remarks: "Payment for goods",
			},
			mockSetup: func(m *MockUserService) {
				m.On("Pay", "test-user-id", mock.AnythingOfType("*models.PayRequest")).Return(&models.PayResponse{
					PaymentID:     "pay-123",
					Amount:        25000,
					Remarks:       "Payment for goods",
					BalanceBefore: 100000,
					BalanceAfter:  75000,
					CreatedDate:   "2024-01-01 00:00:00",
				}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"status": "SUCCESS",
				"result": map[string]interface{}{
					"payment_id":     "pay-123",
					"amount":         float64(25000),
					"remarks":        "Payment for goods",
					"balance_before": float64(100000),
					"balance_after":  float64(75000),
					"created_date":   "2024-01-01 00:00:00",
				},
			},
		},
		{
			name:        "Invalid JSON",
			requestBody: "invalid json",
			mockSetup: func(m *MockUserService) {
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"status":  "FAILED",
				"message": utils.ErrInvalidRequest,
			},
		},
		{
			name: "Insufficient Balance",
			requestBody: models.PayRequest{
				Amount:  200000,
				Remarks: "Large payment",
			},
			mockSetup: func(m *MockUserService) {
				m.On("Pay", "test-user-id", mock.AnythingOfType("*models.PayRequest")).Return(nil, utils.NewCustomError(utils.ErrBalanceNotEnough, 400))
			},
			expectedStatus: 400,
			expectedBody: map[string]interface{}{
				"status":  "FAILED",
				"message": utils.ErrBalanceNotEnough,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockUserService)
			tt.mockSetup(mockService)

			router := setupTestRouter(mockService)

			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/pay", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)
			assert.Equal(t, tt.expectedBody["status"], response["status"])

			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_Transfer(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockUserService)
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name: "Success Transfer",
			requestBody: models.TransferRequest{
				TargetUser: "550e8400-e29b-41d4-a716-446655440000",
				Amount:     30000,
				Remarks:    "Transfer to friend",
			},
			mockSetup: func(m *MockUserService) {
				m.On("Transfer", "test-user-id", mock.AnythingOfType("*models.TransferRequest")).Return(&models.TransferResponse{
					TransferID:    "",
					Amount:        30000,
					Remarks:       "Transfer to friend",
					BalanceBefore: 100000,
					BalanceAfter:  100000,
					CreatedDate:   "2024-01-01 00:00:00",
				}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"status": "SUCCESS",
				"result": map[string]interface{}{
					"transfer_id":    "",
					"amount":         float64(30000),
					"remarks":        "Transfer to friend",
					"balance_before": float64(100000),
					"balance_after":  float64(100000),
					"created_date":   "2024-01-01 00:00:00",
				},
			},
		},
		{
			name:        "Invalid JSON",
			requestBody: "invalid json",
			mockSetup: func(m *MockUserService) {
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"status":  "FAILED",
				"message": utils.ErrInvalidRequest,
			},
		},
		{
			name: "Target User Not Found",
			requestBody: models.TransferRequest{
				TargetUser: "550e8400-e29b-41d4-a716-446655440000",
				Amount:     30000,
				Remarks:    "Transfer test",
			},
			mockSetup: func(m *MockUserService) {
				m.On("Transfer", "test-user-id", mock.AnythingOfType("*models.TransferRequest")).Return(nil, utils.NewCustomError("Target user not found", 404))
			},
			expectedStatus: 404,
			expectedBody: map[string]interface{}{
				"status":  "FAILED",
				"message": "Target user not found",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockUserService)
			tt.mockSetup(mockService)

			router := setupTestRouter(mockService)

			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/transfer", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)
			assert.Equal(t, tt.expectedBody["status"], response["status"])

			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_Transactions(t *testing.T) {
	tests := []struct {
		name           string
		mockSetup      func(*MockUserService)
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name: "Success Get Transactions",
			mockSetup: func(m *MockUserService) {
				transactions := []models.TransactionItem{
					{
						TransactionID:   "txn-1",
						Status:          "SUCCESS",
						TransactionType: "DEBIT",
						Amount:          50000,
						Remarks:         "Top up",
						BalanceBefore:   0,
						BalanceAfter:    50000,
						CreatedDate:     "2024-01-01 00:00:00",
					},
					{
						TransactionID:   "txn-2",
						Status:          "SUCCESS",
						TransactionType: "CREDIT",
						Amount:          25000,
						Remarks:         "Payment",
						BalanceBefore:   50000,
						BalanceAfter:    25000,
						CreatedDate:     "2024-01-01 01:00:00",
					},
				}
				m.On("GetTransactions", "test-user-id").Return(transactions, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"status": "SUCCESS",
				"result": []interface{}{
					map[string]interface{}{
						"transaction_id":   "txn-1",
						"status":           "SUCCESS",
						"transaction_type": "DEBIT",
						"amount":           float64(50000),
						"remarks":          "Top up",
						"balance_before":   float64(0),
						"balance_after":    float64(50000),
						"created_date":     "2024-01-01 00:00:00",
					},
					map[string]interface{}{
						"transaction_id":   "txn-2",
						"status":           "SUCCESS",
						"transaction_type": "CREDIT",
						"amount":           float64(25000),
						"remarks":          "Payment",
						"balance_before":   float64(50000),
						"balance_after":    float64(25000),
						"created_date":     "2024-01-01 01:00:00",
					},
				},
			},
		},
		{
			name: "User Not Found",
			mockSetup: func(m *MockUserService) {
				m.On("GetTransactions", "test-user-id").Return(nil, utils.NewCustomError(utils.ErrNotFound, 404))
			},
			expectedStatus: 404,
			expectedBody: map[string]interface{}{
				"status":  "FAILED",
				"message": utils.ErrNotFound,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockUserService)
			tt.mockSetup(mockService)

			router := setupTestRouter(mockService)

			req, _ := http.NewRequest("GET", "/transactions", nil)

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)
			assert.Equal(t, tt.expectedBody["status"], response["status"])

			mockService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_UpdateProfile(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockUserService)
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name: "Success Update Profile",
			requestBody: models.UpdateProfileRequest{
				FirstName: "John Updated",
				LastName:  "Doe Updated",
				Address:   "New Address",
			},
			mockSetup: func(m *MockUserService) {
				m.On("UpdateProfile", "test-user-id", mock.AnythingOfType("*models.UpdateProfileRequest")).Return(&models.UserResponse{
					UserID:      "test-user-id",
					FirstName:   "John Updated",
					LastName:    "Doe Updated",
					PhoneNumber: "08123456789",
					Address:     "New Address",
					CreatedDate: "2024-01-01 00:00:00",
				}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"status": "SUCCESS",
				"result": map[string]interface{}{
					"user_id":      "test-user-id",
					"first_name":   "John Updated",
					"last_name":    "Doe Updated",
					"phone_number": "08123456789",
					"address":      "New Address",
					"created_date": "2024-01-01 00:00:00",
				},
			},
		},
		{
			name:        "Invalid JSON",
			requestBody: "invalid json",
			mockSetup: func(m *MockUserService) {
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"status":  "FAILED",
				"message": utils.ErrInvalidRequest,
			},
		},
		{
			name: "User Not Found",
			requestBody: models.UpdateProfileRequest{
				FirstName: "John",
				LastName:  "Doe",
				Address:   "New Address",
			},
			mockSetup: func(m *MockUserService) {
				m.On("UpdateProfile", "test-user-id", mock.AnythingOfType("*models.UpdateProfileRequest")).Return(nil, utils.NewCustomError(utils.ErrNotFound, 404))
			},
			expectedStatus: 404,
			expectedBody: map[string]interface{}{
				"status":  "FAILED",
				"message": utils.ErrNotFound,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockUserService)
			tt.mockSetup(mockService)

			router := setupTestRouter(mockService)

			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("PUT", "/profile", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)
			assert.Equal(t, tt.expectedBody["status"], response["status"])

			mockService.AssertExpectations(t)
		})
	}
}
