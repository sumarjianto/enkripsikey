package models

import (
	"time"
)

type Token struct {
	ID         string    `gorm:"type:char(36);primaryKey" json:"id"` // UUID
	Ciphertext string    `json:"ciphertext"`
	KeyName    string    `json:"key_name"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
