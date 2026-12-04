package handlers

import (
	"net/http"
	"simREPO/config"
	"simREPO/models"

	"github.com/gin-gonic/gin"
)

type UserInput struct {
	Id       uint   `gorm:"primaryKey" json:"id"`
	Username string `gorm:"not null" json:"username"`
	Password string `gorm: "not null" json:"password"`
}

func CreateUser(c *gin.Context) {
	var input UserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Validation failed",
			"details": err.Error(),
		})
		return
	}
	result := config.DB.Create(&input)
	if result.Error != nil {
		// Check for unique constraint violations
		c.JSON(http.StatusConflict, gin.H{
			"error": "Usuario ya existe",
		})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "User created successfully",
		"user":    input,
	})
}
func GetUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	result := config.DB.First(&user, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "No se encontro al usuario",
		})
		return
	}
	c.JSON(http.StatusOK, user)
}
func ListUsers(c *gin.Context) {
	var users []models.User
	result := config.DB.Find(&users)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "No hay usuarios",
		})
		return
	}
	c.JSON(http.StatusOK, users)
}
