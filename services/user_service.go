package services

import (
	"crypto/sha256"
	"fmt"
	"go-transactions-api/models"
	"go-transactions-api/repositories"
	"go-transactions-api/utils"
	"log"
	"time"

	"gorm.io/gorm"
)

type TransferRequest struct {
	SenderID   string
	ReceiverID string
	Amount     int64
	Remarks    string
	Response   chan TransferResult
}

type TransferResult struct {
	TransferID string
	Success    bool
	Error      error
}

type UserService interface {
	Register(req *models.RegisterRequest) (*models.UserResponse, error)
	Login(req *models.LoginRequest) (map[string]string, error)
	TopUp(userID string, req *models.TopUpRequest) (*models.TopUpResponse, error)
	Pay(userID string, req *models.PayRequest) (*models.PayResponse, error)
	Transfer(userID string, req *models.TransferRequest) (*models.TransferResponse, error)
	GetTransactions(userID string) ([]models.TransactionItem, error)
	UpdateProfile(userID string, req *models.UpdateProfileRequest) (*models.UserResponse, error)
}

type userService struct {
	userRepository        repositories.UserRepository
	transactionRepository repositories.TransactionRepository
	db                    *gorm.DB
	transferQueue         chan TransferRequest
}

func NewUserService(userRepository repositories.UserRepository, transactionRepository repositories.TransactionRepository, db *gorm.DB) UserService {
	service := &userService{
		userRepository:        userRepository,
		transactionRepository: transactionRepository,
		db:                    db,
		transferQueue:         make(chan TransferRequest, 100), // Buffer size 100
	}

	// Start transfer worker
	go service.transferWorker()

	return service
}

func (s *userService) Register(req *models.RegisterRequest) (*models.UserResponse, error) {
	existingUser, _ := s.userRepository.FindByPhoneNumber(req.PhoneNumber)
	if existingUser != nil {
		return nil, utils.NewCustomError(utils.ErrPhoneNumberAlreadyRegistered, 409)
	}

	hashedPIN := s.hashPIN(req.PIN)
	user := &models.User{
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		PhoneNumber: req.PhoneNumber,
		Address:     req.Address,
		PIN:         hashedPIN,
	}

	if err := s.userRepository.Create(user); err != nil {
		return nil, utils.NewCustomError(utils.ErrInternalServer, 500)
	}

	return &models.UserResponse{
		UserID:      user.ID,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		PhoneNumber: user.PhoneNumber,
		Address:     user.Address,
		Balance:     user.Balance,
		CreatedDate: user.CreatedDate.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *userService) Login(req *models.LoginRequest) (map[string]string, error) {
	user, err := s.userRepository.FindByPhoneNumber(req.PhoneNumber)
	if err != nil || user == nil {
		return nil, utils.NewCustomError(utils.ErrPhoneNumberAndPINNotMatch, 401)
	}

	hashedPIN := s.hashPIN(req.PIN)
	if user.PIN != hashedPIN {
		return nil, utils.NewCustomError(utils.ErrPhoneNumberAndPINNotMatch, 401)
	}

	accessToken, err := utils.GenerateToken(user.ID)
	if err != nil {
		return nil, utils.NewCustomError(utils.ErrInternalServer, 500)
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID)
	if err != nil {
		return nil, utils.NewCustomError(utils.ErrInternalServer, 500)
	}

	return map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	}, nil
}

type topUpOperation struct {
	user    *models.User
	request *models.TopUpRequest
}

func (s *userService) TopUp(userID string, req *models.TopUpRequest) (*models.TopUpResponse, error) {
	user, err := s.userRepository.FindByID(userID)
	if err != nil || user == nil {
		return nil, utils.NewCustomError(utils.ErrNotFound, 404)
	}

	balanceBefore := user.Balance
	balanceAfter := balanceBefore + req.Amount

	txn := &models.Transaction{
		UserID:          user.ID,
		TransactionType: "CREDIT",
		Amount:          req.Amount,
		Remarks:         "Top Up",
		BalanceBefore:   balanceBefore,
		BalanceAfter:    balanceAfter,
		Status:          "SUCCESS",
	}

	if err := s.db.Transaction(func(tx *gorm.DB) error {
		user.Balance = balanceAfter
		if err := tx.Save(user).Error; err != nil {
			return err
		}
		if err := tx.Create(txn).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, utils.NewCustomError(utils.ErrInternalServer, 500)
	}

	return &models.TopUpResponse{
		TopUpID:       txn.ID,
		AmountTopUp:   req.Amount,
		BalanceBefore: balanceBefore,
		BalanceAfter:  balanceAfter,
		CreatedDate:   txn.CreatedDate.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *userService) Pay(userID string, req *models.PayRequest) (*models.PayResponse, error) {
	user, err := s.userRepository.FindByID(userID)
	if err != nil || user == nil {
		return nil, utils.NewCustomError(utils.ErrNotFound, 404)
	}

	if user.Balance < req.Amount {
		return nil, utils.NewCustomError(utils.ErrBalanceNotEnough, 400)
	}

	balanceBefore := user.Balance
	balanceAfter := balanceBefore - req.Amount

	txn := &models.Transaction{
		UserID:          user.ID,
		TransactionType: "DEBIT",
		Amount:          req.Amount,
		Remarks:         req.Remarks,
		BalanceBefore:   balanceBefore,
		BalanceAfter:    balanceAfter,
		Status:          "SUCCESS",
	}

	if err := s.db.Transaction(func(tx *gorm.DB) error {
		user.Balance = balanceAfter
		if err := tx.Save(user).Error; err != nil {
			return err
		}
		if err := tx.Create(txn).Error; err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, utils.NewCustomError(utils.ErrInternalServer, 500)
	}

	return &models.PayResponse{
		PaymentID:     txn.ID,
		Amount:        req.Amount,
		Remarks:       req.Remarks,
		BalanceBefore: balanceBefore,
		BalanceAfter:  balanceAfter,
		CreatedDate:   txn.CreatedDate.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *userService) Transfer(userID string, req *models.TransferRequest) (*models.TransferResponse, error) {
	sender, err := s.userRepository.FindByID(userID)
	if err != nil || sender == nil {
		return nil, utils.NewCustomError(utils.ErrNotFound, 404)
	}

	receiver, err := s.userRepository.FindByID(req.TargetUser)
	if err != nil || receiver == nil {
		return nil, utils.NewCustomError("Target user not found", 404)
	}

	if sender.Balance < req.Amount {
		return nil, utils.NewCustomError(utils.ErrBalanceNotEnough, 400)
	}

	// Create transfer request for background processing
	transferReq := TransferRequest{
		SenderID:   sender.ID,
		ReceiverID: receiver.ID,
		Amount:     req.Amount,
		Remarks:    req.Remarks,
		Response:   make(chan TransferResult, 1),
	}

	// Send to transfer queue (non-blocking)
	select {
	case s.transferQueue <- transferReq:
		// Transfer queued successfully
	default:
		// Queue is full, return error
		return nil, utils.NewCustomError("Transfer queue is full, please try again later", 503)
	}

	// Return immediate response with pending status
	return &models.TransferResponse{
		TransferID:    "",
		Amount:        req.Amount,
		Remarks:       req.Remarks,
		BalanceBefore: sender.Balance,
		BalanceAfter:  sender.Balance,
		CreatedDate:   time.Now().Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *userService) transferWorker() {
	for transferReq := range s.transferQueue {
		go s.processTransfer(transferReq)
	}
}

func (s *userService) processTransfer(req TransferRequest) {
	defer close(req.Response)

	// Get fresh data from database
	sender, err := s.userRepository.FindByID(req.SenderID)
	if err != nil || sender == nil {
		log.Printf("Transfer failed: sender not found - %v", err)
		req.Response <- TransferResult{Success: false, Error: err}
		return
	}

	receiver, err := s.userRepository.FindByID(req.ReceiverID)
	if err != nil || receiver == nil {
		log.Printf("Transfer failed: receiver not found - %v", err)
		req.Response <- TransferResult{Success: false, Error: err}
		return
	}

	// Double-check balance (in case it changed)
	if sender.Balance < req.Amount {
		log.Printf("Transfer failed: insufficient balance for user %s", req.SenderID)
		req.Response <- TransferResult{Success: false, Error: fmt.Errorf("insufficient balance")}
		return
	}

	// Prepare transaction data
	senderBalanceBefore := sender.Balance
	senderBalanceAfter := senderBalanceBefore - req.Amount
	receiverBalanceBefore := receiver.Balance
	receiverBalanceAfter := receiverBalanceBefore + req.Amount

	senderTxn := &models.Transaction{
		UserID:          sender.ID,
		TransactionType: "DEBIT",
		Amount:          req.Amount,
		Remarks:         req.Remarks,
		BalanceBefore:   senderBalanceBefore,
		BalanceAfter:    senderBalanceAfter,
		Status:          "SUCCESS",
	}

	receiverTxn := &models.Transaction{
		UserID:          receiver.ID,
		TransactionType: "CREDIT",
		Amount:          req.Amount,
		Remarks:         req.Remarks,
		BalanceBefore:   receiverBalanceBefore,
		BalanceAfter:    receiverBalanceAfter,
		Status:          "SUCCESS",
	}

	// Execute transfer in database transaction
	err = s.db.Transaction(func(tx *gorm.DB) error {
		sender.Balance = senderBalanceAfter
		receiver.Balance = receiverBalanceAfter

		if err := tx.Save(sender).Error; err != nil {
			return err
		}
		if err := tx.Save(receiver).Error; err != nil {
			return err
		}
		if err := tx.Create(senderTxn).Error; err != nil {
			return err
		}
		if err := tx.Create(receiverTxn).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		log.Printf("Transfer failed in database transaction: %v", err)
		req.Response <- TransferResult{Success: false, Error: err}
		return
	}

	log.Printf("Transfer completed successfully: %s -> %s, amount: %d", req.SenderID, req.ReceiverID, req.Amount)
	req.Response <- TransferResult{
		TransferID: senderTxn.ID,
		Success:    true,
		Error:      nil,
	}
}

func (s *userService) GetTransactions(userID string) ([]models.TransactionItem, error) {
	_, err := s.userRepository.FindByID(userID)
	if err != nil {
		return nil, utils.NewCustomError(utils.ErrNotFound, 404)
	}

	transactions, err := s.transactionRepository.FindByUserID(userID)
	if err != nil {
		return nil, utils.NewCustomError(utils.ErrInternalServer, 500)
	}

	var result []models.TransactionItem
	for _, txn := range transactions {
		result = append(result, models.TransactionItem{
			TransactionID:   txn.ID,
			Status:          txn.Status,
			UserID:          txn.UserID,
			TransactionType: txn.TransactionType,
			Amount:          txn.Amount,
			Remarks:         txn.Remarks,
			BalanceBefore:   txn.BalanceBefore,
			BalanceAfter:    txn.BalanceAfter,
			CreatedDate:     txn.CreatedDate.Format("2006-01-02 15:04:05"),
		})
	}

	return result, nil
}

func (s *userService) UpdateProfile(userID string, req *models.UpdateProfileRequest) (*models.UserResponse, error) {
	user, err := s.userRepository.FindByID(userID)
	if err != nil || user == nil {
		return nil, utils.NewCustomError(utils.ErrNotFound, 404)
	}

	user.FirstName = req.FirstName
	user.LastName = req.LastName
	user.Address = req.Address

	if err := s.userRepository.Update(user); err != nil {
		return nil, utils.NewCustomError(utils.ErrInternalServer, 500)
	}

	return &models.UserResponse{
		UserID:      user.ID,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		PhoneNumber: user.PhoneNumber,
		Address:     user.Address,
		Balance:     user.Balance,
		CreatedDate: user.CreatedDate.Format("2006-01-02 15:04:05"),
		UpdatedDate: user.UpdatedDate.Format("2006-01-02 15:04:05"),
	}, nil
}

func (s *userService) hashPIN(pin string) string {
	hash := sha256.Sum256([]byte(pin))
	return fmt.Sprintf("%x", hash)
}
