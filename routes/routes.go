package routes

import (
	"go-transactions-api/handlers"
	"go-transactions-api/middleware"
	"go-transactions-api/repositories"
	"go-transactions-api/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB) {
	userRepo := repositories.NewUserRepository(db)
	txnRepo := repositories.NewTransactionRepository(db)
	userService := services.NewUserService(userRepo, txnRepo, db)
	userHandler := handlers.NewUserHandler(userService)

	public := router.Group("/")
	{
		public.POST("register", userHandler.Register)
		public.POST("login", userHandler.Login)
	}

	protected := router.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.POST("topup", userHandler.TopUp)
		protected.POST("pay", userHandler.Pay)
		protected.POST("transfer", userHandler.Transfer)
		protected.GET("transactions", userHandler.Transactions)
		protected.PUT("profile", userHandler.UpdateProfile)
	}
}
