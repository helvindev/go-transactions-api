package main

import (
	"log"
	"os"

	"go-transactions-api/config"
	"go-transactions-api/middleware"
	"go-transactions-api/migrations"
	"go-transactions-api/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}
}

func main() {
	config.InitDB()
	migrations.Migrate(config.GetDB())

	router := gin.Default()

	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.ErrorHandlingMiddleware())
	routes.SetupRoutes(router, config.GetDB())

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s\n", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
