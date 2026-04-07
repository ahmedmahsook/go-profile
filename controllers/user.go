package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"ecommerce/config"
	"ecommerce/models"
)

// CREATE USER
func CreateUser(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(500, gin.H{"error": "Failed to create user"})
		return
	}

	c.JSON(200, user)
}

// GET ALL USERS
func GetUsers(c *gin.Context) {
	var users []models.User

	config.DB.Preload("Profile").Find(&users)

	c.JSON(200, users)
}

// GET SINGLE USER
func GetUser(c *gin.Context) {
	id := c.Param("id")

	var user models.User

	if err := config.DB.Preload("Profile").First(&user, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "User not found"})
		return
	}

	c.JSON(200, user)
}

// UPDATE USER
func UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var user models.User

	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(404, gin.H{"error": "User not found"})
		return
	}

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	config.DB.Save(&user)

	c.JSON(200, user)
}

// DELETE USER
func DeleteUser(c *gin.Context) {
	id := c.Param("id")

	config.DB.Delete(&models.User{}, id)

	c.JSON(200, gin.H{"message": "User deleted"})
}

// LOGIN
func Login(c *gin.Context) {
	var input models.User
	var user models.User

	c.ShouldBindJSON(&input)

	if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		c.JSON(401, gin.H{"error": "Invalid credentials"})
		return
	}

	if user.Password != input.Password {
		c.JSON(401, gin.H{"error": "Invalid credentials"})
		return
	}

	c.JSON(200, gin.H{"message": "Login successful"})
}