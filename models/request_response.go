package models

type RegisterRequest struct {
	FirstName   string `json:"first_name" binding:"required"`
	LastName    string `json:"last_name" binding:"required"`
	PhoneNumber string `json:"phone_number" binding:"required"`
	Address     string `json:"address" binding:"required"`
	PIN         string `json:"pin" binding:"required,len=6"`
}

type LoginRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
	PIN         string `json:"pin" binding:"required"`
}

type TopUpRequest struct {
	Amount int64 `json:"amount" binding:"required,gt=0"`
}

type PayRequest struct {
	Amount  int64  `json:"amount" binding:"required,gt=0"`
	Remarks string `json:"remarks" binding:"required"`
}

type TransferRequest struct {
	TargetUser string `json:"target_user" binding:"required,uuid"`
	Amount     int64  `json:"amount" binding:"required,gt=0"`
	Remarks    string `json:"remarks" binding:"required"`
}

type UpdateProfileRequest struct {
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Address   string `json:"address" binding:"required"`
}

type RegisterResponse struct {
	Status string       `json:"status"`
	Result UserResponse `json:"result"`
}

type LoginResponse struct {
	Status string `json:"status"`
	Result struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	} `json:"result"`
}

type TopUpResponse struct {
	TopUpID       string `json:"top_up_id"`
	AmountTopUp   int64  `json:"amount_top_up"`
	BalanceBefore int64  `json:"balance_before"`
	BalanceAfter  int64  `json:"balance_after"`
	CreatedDate   string `json:"created_date"`
}

type PayResponse struct {
	PaymentID     string `json:"payment_id"`
	Amount        int64  `json:"amount"`
	Remarks       string `json:"remarks"`
	BalanceBefore int64  `json:"balance_before"`
	BalanceAfter  int64  `json:"balance_after"`
	CreatedDate   string `json:"created_date"`
}

type TransferResponse struct {
	TransferID    string `json:"transfer_id"`
	Amount        int64  `json:"amount"`
	Remarks       string `json:"remarks"`
	BalanceBefore int64  `json:"balance_before"`
	BalanceAfter  int64  `json:"balance_after"`
	CreatedDate   string `json:"created_date"`
}

type TransactionItem struct {
	TransactionID   string `json:"transaction_id"`
	Status          string `json:"status"`
	UserID          string `json:"user_id"`
	TransactionType string `json:"transaction_type"`
	Amount          int64  `json:"amount"`
	Remarks         string `json:"remarks"`
	BalanceBefore   int64  `json:"balance_before"`
	BalanceAfter    int64  `json:"balance_after"`
	CreatedDate     string `json:"created_date"`
}

type UserResponse struct {
	UserID      string `json:"user_id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	PhoneNumber string `json:"phone_number"`
	Address     string `json:"address"`
	Balance     int64  `json:"balance"`
	CreatedDate string `json:"created_date"`
	UpdatedDate string `json:"updated_date,omitempty"`
}

type ErrorResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type ListTransactionResponse struct {
	Status string            `json:"status"`
	Result []TransactionItem `json:"result"`
}

type SimpleResponse struct {
	Status string      `json:"status"`
	Result interface{} `json:"result"`
}
