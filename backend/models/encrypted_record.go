package models

import "gorm.io/gorm"

// EncryptedRecord tracks bulk encryption results for idempotency.
// PlaintextHash is SHA-256(plaintext + key_name) to detect duplicates.
type EncryptedRecord struct {
	gorm.Model
	PlaintextHash string `json:"plaintext_hash" gorm:"size:64;index:idx_hash_key,unique"`
	KeyName       string `json:"key_name" gorm:"size:255;index:idx_hash_key,unique"`
	Ciphertext    string `json:"ciphertext" gorm:"type:text"`
}
