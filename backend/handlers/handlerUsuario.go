package handlers

import (
	"errors"
	"net/http"
	"simREPO/config"
	"simREPO/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Rol      string `json:"rol" binding:"required"`
}
type EditUserInput struct {
	Username *string `json:"username" binding:"omitempty"`
	Password *string `json:"password" binding:"omitempty,min=6"`
	Rol      *string `json:"rol" binding:"omitempty"`
}

func CreateUser(c *gin.Context) {
	var input UserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed", "details": err.Error()})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "No se pudo procesar la contraseña"})
		return
	}

	user := models.User{Username: input.Username, Password: string(hash)}
	if err := config.DB.Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			c.JSON(http.StatusConflict, gin.H{"error": "Usuario ya existe"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error al crear usuario"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Usuario creado con exito", "user": user})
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
func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	result := config.DB.First(&user, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "No se encontro al usuario",
		})
		return
	}

	resulta := config.DB.Unscoped().Delete(&user)
	if resulta.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete user",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "User permanently deleted",
	})

}
func EditUser(c *gin.Context) {
	id := c.Param("id")
	var user models.User
	result := config.DB.First(&user, id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "No se encontro al usuario",
		})
		return
	}
	var input EditUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Validation failed",
			"details": err.Error(),
		})
		return
	}
	// Build a map of fields to update
	// This allows for partial updates without overwriting with zero values
	updates := make(map[string]interface{})
	if input.Username != nil {
		updates["username"] = *input.Username
	}
	if input.Password != nil {
		updates["password"] = *input.Password
	}
	if input.Rol != nil {
		updates["rol"] = *input.Username
	}
	results := config.DB.Model(&user).Updates(updates)
	if results.Error != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": "Update failed",
		})
		return
	}
	config.DB.First(&user, id)

	c.JSON(http.StatusOK, gin.H{
		"message": "Usuario editado con exito",
		"user":    user,
	})
}
