package controllers

import (
	"encoding/base64"
	"fmt"
	"net/http"

	"github.com/enkripsikey/backend/database"
	"github.com/enkripsikey/backend/models"
	"github.com/enkripsikey/backend/utils"
	"github.com/enkripsikey/backend/vault"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TokenizeRequest struct {
	KeyName   string `json:"key_name" binding:"required"`
	Plaintext string `json:"plaintext" binding:"required"`
}

type DetokenizeRequest struct {
	Token string `json:"token" binding:"required"`
}

func Tokenize(c *gin.Context) {
	var req TokenizeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	encodedPlaintext := base64.StdEncoding.EncodeToString([]byte(req.Plaintext))
	path := fmt.Sprintf("transit/encrypt/%s", req.KeyName)
	data := map[string]interface{}{
		"plaintext": encodedPlaintext,
	}

	secret, err := vault.Client.Logical().Write(path, data)
	if err != nil || secret == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Encryption failed", "details": err.Error()})
		return
	}

	ciphertext := secret.Data["ciphertext"].(string)

	tokenRecord := models.Token{
		ID:         uuid.New().String(),
		Ciphertext: ciphertext,
		KeyName:    req.KeyName,
	}

	if result := database.DB.Create(&tokenRecord); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to save token to database", "details": result.Error.Error()})
		return
	}

	// Extract UserID if available from context (set by AuthMiddleware)
	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "tokenize", req.KeyName, c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"token":   tokenRecord.ID,
	})
}

func Detokenize(c *gin.Context) {
	var req DetokenizeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	var tokenRecord models.Token
	if err := database.DB.Where("id = ?", req.Token).First(&tokenRecord).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "Token not found"})
		return
	}

	path := fmt.Sprintf("transit/decrypt/%s", tokenRecord.KeyName)
	data := map[string]interface{}{
		"ciphertext": tokenRecord.Ciphertext,
	}

	secret, err := vault.Client.Logical().Write(path, data)
	if err != nil || secret == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Decryption failed", "details": err.Error()})
		return
	}

	encodedPlaintext, ok := secret.Data["plaintext"].(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Invalid decryption response from vault"})
		return
	}

	decodedPlaintext, err := base64.StdEncoding.DecodeString(encodedPlaintext)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to decode plaintext"})
		return
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "detokenize", tokenRecord.KeyName, c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"plaintext": string(decodedPlaintext),
	})
}
