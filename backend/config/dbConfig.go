package config

import (
	"fmt"
	"log"
	"os"
	"simREPO/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		TranslateError: true, // permite detectar gorm.ErrDuplicatedKey
	})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Crea o actualiza las tablas según tus structs
	if err := db.AutoMigrate(&models.User{}); err != nil {
		log.Fatal("Failed to migrate:", err)
	}

	DB = db
	log.Println("Conectado a la base de datos")
}
