package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name     string `json:"name"`
	Email    string `gorm:"uniqueIndex;size:255" json:"email"`
	Password string `json:"-"` // Hidden from JSON responses
}
