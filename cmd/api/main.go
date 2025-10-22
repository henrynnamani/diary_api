package main

import (
	"diary_api/cmd/api/controller"
	handler "diary_api/cmd/api/service"
	database "diary_api/internal"
	"diary_api/internal/middleware"
	"diary_api/internal/model"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	loadEnv()
	loadDatabase()
	serveApplication()
}

func loadDatabase() {
	database.ConnectDB()
	database.Database.AutoMigrate(&model.User{})
	database.Database.AutoMigrate(&model.Entry{})
}

func serveApplication() {
	router := gin.Default()

	publicRoute := router.Group("/auth")

	publicRoute.POST("/register", controller.Register)
	publicRoute.POST("/login", controller.Login)

	protectedRoute := router.Group("/api")

	protectedRoute.Use(middleware.JWTAuthMiddleware())

	protectedRoute.POST("/entry", controller.AddEntry)
	protectedRoute.GET("/entry", handler.GetAllEntries)

	router.Run(":8000")
	fmt.Println("Server is running on port 8000")
}

func loadEnv() {
	err := godotenv.Load(".env")

	if err != nil {
		log.Fatal("Error loading .env file")
	}
}
