package handlers

import (
	"net/http"

	"go-transactions-api/models"
	"go-transactions-api/services"
	"go-transactions-api/utils"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService services.UserService
}

func NewUserHandler(userService services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req models.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Status:  "FAILED",
			Message: utils.ErrInvalidRequest,
		})
		return
	}

	userResponse, err := h.userService.Register(&req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, models.RegisterResponse{
		Status: "SUCCESS",
		Result: *userResponse,
	})
}

func (h *UserHandler) Login(c *gin.Context) {
	var req models.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Status:  "FAILED",
			Message: utils.ErrInvalidRequest,
		})
		return
	}

	tokens, err := h.userService.Login(&req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "SUCCESS",
		"result": gin.H{
			"access_token":  tokens["access_token"],
			"refresh_token": tokens["refresh_token"],
		},
	})
}

func (h *UserHandler) getUserID(c *gin.Context) (string, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return "", false
	}

	id, ok := userID.(string)
	return id, ok
}

func (h *UserHandler) TopUp(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Status: "FAILED", Message: utils.ErrUnauthorized})
		return
	}

	var req models.TopUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Status: "FAILED", Message: utils.ErrInvalidRequest})
		return
	}

	result, err := h.userService.TopUp(userID, &req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, models.SimpleResponse{Status: "SUCCESS", Result: result})
}

func (h *UserHandler) Pay(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Status: "FAILED", Message: utils.ErrUnauthorized})
		return
	}

	var req models.PayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Status: "FAILED", Message: utils.ErrInvalidRequest})
		return
	}

	result, err := h.userService.Pay(userID, &req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, models.SimpleResponse{Status: "SUCCESS", Result: result})
}

func (h *UserHandler) Transfer(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Status: "FAILED", Message: utils.ErrUnauthorized})
		return
	}

	var req models.TransferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Status: "FAILED", Message: utils.ErrInvalidRequest})
		return
	}

	result, err := h.userService.Transfer(userID, &req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, models.SimpleResponse{Status: "SUCCESS", Result: result})
}

func (h *UserHandler) Transactions(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Status: "FAILED", Message: utils.ErrUnauthorized})
		return
	}

	result, err := h.userService.GetTransactions(userID)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, models.ListTransactionResponse{Status: "SUCCESS", Result: result})
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, ok := h.getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, models.ErrorResponse{Status: "FAILED", Message: utils.ErrUnauthorized})
		return
	}

	var req models.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{Status: "FAILED", Message: utils.ErrInvalidRequest})
		return
	}

	result, err := h.userService.UpdateProfile(userID, &req)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, models.RegisterResponse{Status: "SUCCESS", Result: *result})
}

func handleError(c *gin.Context, err error) {
	if customErr, ok := err.(utils.CustomError); ok {
		c.JSON(customErr.Code, models.ErrorResponse{Status: "FAILED", Message: customErr.Message})
		return
	}

	c.JSON(http.StatusInternalServerError, models.ErrorResponse{Status: "FAILED", Message: utils.ErrInternalServer})
}
