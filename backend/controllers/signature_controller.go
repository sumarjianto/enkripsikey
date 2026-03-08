package controllers

import (
	"encoding/base64"
	"fmt"
	"net/http"

	"github.com/enkripsikey/backend/utils"
	"github.com/enkripsikey/backend/vault"
	"github.com/gin-gonic/gin"
)

type SignRequest struct {
	KeyName string `json:"key_name" binding:"required"`
	Payload string `json:"payload" binding:"required"`
}

type VerifyRequest struct {
	KeyName   string `json:"key_name" binding:"required"`
	Payload   string `json:"payload" binding:"required"`
	Signature string `json:"signature" binding:"required"`
}

func Sign(c *gin.Context) {
	var req SignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	encodedPayload := base64.StdEncoding.EncodeToString([]byte(req.Payload))
	path := fmt.Sprintf("transit/sign/%s", req.KeyName)
	data := map[string]interface{}{
		"input": encodedPayload,
	}

	secret, err := vault.Client.Logical().Write(path, data)
	if err != nil || secret == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Signing failed", "details": err.Error()})
		return
	}

	signature, ok := secret.Data["signature"].(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Invalid signature response from vault"})
		return
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "sign", req.KeyName, c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"signature": signature,
	})
}

func VerifySignature(c *gin.Context) {
	var req VerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	encodedPayload := base64.StdEncoding.EncodeToString([]byte(req.Payload))
	path := fmt.Sprintf("transit/verify/%s", req.KeyName)
	data := map[string]interface{}{
		"input":     encodedPayload,
		"signature": req.Signature,
	}

	secret, err := vault.Client.Logical().Write(path, data)
	if err != nil || secret == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Verification failed", "details": err.Error()})
		return
	}

	isValid, ok := secret.Data["valid"].(bool)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Invalid verify response from vault"})
		return
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "verify", req.KeyName, c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"valid":   isValid,
	})
}
