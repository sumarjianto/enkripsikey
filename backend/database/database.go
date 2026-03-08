package database

import (
	"fmt"
	"log"
	"os"

	"github.com/enkripsikey/backend/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Printf("Warning/Error: Failed to connect to database: %v", err)
		return
	}

	log.Println("Database connection successful")

	// Migrate schemas automatically
	err = DB.AutoMigrate(&models.User{}, &models.AuditLog{}, &models.Token{}, &models.EncryptedRecord{})
	if err != nil {
		log.Printf("Warning/Error: Failed to migrate database schemas: %v", err)
	}

	// Seed default admin user if none exists
	var userCount int64
	DB.Model(&models.User{}).Count(&userCount)
	if userCount == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
		admin := models.User{
			Name:     "Admin",
			Email:    "admin@filamentphp.com",
			Password: string(hashedPassword),
		}
		DB.Create(&admin)
		log.Println("Seeded default admin user: admin@filamentphp.com / password")
	}
}
