package main

import (
	"ecommerce/config"
	"ecommerce/controllers"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

func main() {

	// Connect DB
	config.ConnectDB()

	// Migrate tables
	config.DB.AutoMigrate(&models.User{}, &models.Profile{})

	// Router
	r := gin.Default()

	// Routes
	r.POST("/users", controllers.CreateUser)
	r.GET("/users", controllers.GetUsers)
	r.GET("/users/:id", controllers.GetUser)
	r.PUT("/users/:id", controllers.UpdateUser)
	r.DELETE("/users/:id", controllers.DeleteUser)
	r.POST("/login", controllers.Login)

	// Run server
	r.Run(":8080")
}