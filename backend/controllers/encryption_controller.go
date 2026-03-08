package controllers

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"

	"github.com/enkripsikey/backend/database"
	"github.com/enkripsikey/backend/models"
	"github.com/enkripsikey/backend/utils"
	"github.com/enkripsikey/backend/vault"
	"github.com/gin-gonic/gin"
)

type EncryptRequest struct {
	Plaintext  string `json:"plaintext" binding:"required"`
	KeyName    string `json:"key_name" binding:"required"`
	ContextStr string `json:"context,omitempty"`
}

type DecryptRequest struct {
	Ciphertext string `json:"ciphertext" binding:"required"`
	KeyName    string `json:"key_name" binding:"required"`
	ContextStr string `json:"context,omitempty"`
}

func Encrypt(c *gin.Context) {
	var req EncryptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	encodedPlaintext := base64.StdEncoding.EncodeToString([]byte(req.Plaintext))

	path := fmt.Sprintf("transit/encrypt/%s", req.KeyName)
	data := map[string]interface{}{
		"plaintext": encodedPlaintext,
	}

	if req.ContextStr != "" {
		data["context"] = base64.StdEncoding.EncodeToString([]byte(req.ContextStr))
	}

	secret, err := vault.Client.Logical().Write(path, data)
	if err != nil || secret == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Encryption failed", "details": err.Error()})
		return
	}

	ciphertext := secret.Data["ciphertext"].(string)

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "encrypt", req.KeyName, c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"ciphertext": ciphertext,
	})
}

func Decrypt(c *gin.Context) {
	var req DecryptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	path := fmt.Sprintf("transit/decrypt/%s", req.KeyName)
	data := map[string]interface{}{
		"ciphertext": req.Ciphertext,
	}

	if req.ContextStr != "" {
		data["context"] = base64.StdEncoding.EncodeToString([]byte(req.ContextStr))
	}

	secret, err := vault.Client.Logical().Write(path, data)
	if err != nil || secret == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Decryption failed", "details": err.Error()})
		return
	}

	encodedPlaintext, ok := secret.Data["plaintext"].(string)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid decryption response from vault"})
		return
	}

	decodedPlaintext, err := base64.StdEncoding.DecodeString(encodedPlaintext)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode plaintext"})
		return
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "decrypt", req.KeyName, c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"plaintext": string(decodedPlaintext),
	})
}

type DataKeyRequest struct {
	KeyName    string `json:"key_name" binding:"required"`
	ContextStr string `json:"context,omitempty"`
	Bits       int    `json:"bits,omitempty"`
}

func GenerateDataKey(c *gin.Context) {
	var req DataKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	path := fmt.Sprintf("transit/datakey/plaintext/%s", req.KeyName)
	data := map[string]interface{}{}

	if req.ContextStr != "" {
		data["context"] = base64.StdEncoding.EncodeToString([]byte(req.ContextStr))
	}
	if req.Bits != 0 {
		data["bits"] = req.Bits
	}

	secret, err := vault.Client.Logical().Write(path, data)
	if err != nil || secret == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Datakey generation failed", "details": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "generate-data-key", req.KeyName, c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"ciphertext": secret.Data["ciphertext"],
		"plaintext":  secret.Data["plaintext"],
	})
}

type RewrapRequest struct {
	Ciphertext string `json:"ciphertext" binding:"required"`
	KeyName    string `json:"key_name" binding:"required"`
	ContextStr string `json:"context,omitempty"`
}

func Rewrap(c *gin.Context) {
	var req RewrapRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	path := fmt.Sprintf("transit/rewrap/%s", req.KeyName)
	data := map[string]interface{}{
		"ciphertext": req.Ciphertext,
	}

	if req.ContextStr != "" {
		data["context"] = base64.StdEncoding.EncodeToString([]byte(req.ContextStr))
	}

	secret, err := vault.Client.Logical().Write(path, data)
	if err != nil || secret == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Rewrap failed", "details": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "rewrap", req.KeyName, c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"ciphertext": secret.Data["ciphertext"],
	})
}

type EncryptBatchRequest struct {
	Plaintexts []string `json:"plaintexts" binding:"required"`
	KeyName    string   `json:"key_name" binding:"required"`
	ContextStr string   `json:"context,omitempty"`
}

type BatchResultItem struct {
	Index      int    `json:"index"`
	Plaintext  string `json:"plaintext"`
	Ciphertext string `json:"ciphertext"`
	Status     string `json:"status"` // "cached", "encrypted", "failed"
}

func hashPlaintext(plaintext, keyName string) string {
	h := sha256.New()
	h.Write([]byte(keyName + ":" + plaintext))
	return hex.EncodeToString(h.Sum(nil))
}

func EncryptBatch(c *gin.Context) {
	var req EncryptBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	results := make([]BatchResultItem, len(req.Plaintexts))

	// Step 1: Hash all plaintexts and lookup existing records
	hashes := make([]string, len(req.Plaintexts))
	for i, pt := range req.Plaintexts {
		hashes[i] = hashPlaintext(pt, req.KeyName)
	}

	// Find existing records in DB
	var existing []models.EncryptedRecord
	database.DB.Where("plaintext_hash IN ? AND key_name = ?", hashes, req.KeyName).Find(&existing)

	existingMap := make(map[string]string) // hash -> ciphertext
	for _, rec := range existing {
		existingMap[rec.PlaintextHash] = rec.Ciphertext
	}

	// Step 2: Separate new items that need encryption
	type pendingItem struct {
		OrigIndex int
		Plaintext string
		Hash      string
	}
	var pending []pendingItem

	cachedCount := 0
	for i, pt := range req.Plaintexts {
		if ct, ok := existingMap[hashes[i]]; ok {
			// Already encrypted — use cached result
			results[i] = BatchResultItem{
				Index:      i,
				Plaintext:  pt,
				Ciphertext: ct,
				Status:     "cached",
			}
			cachedCount++
		} else {
			pending = append(pending, pendingItem{
				OrigIndex: i,
				Plaintext: pt,
				Hash:      hashes[i],
			})
		}
	}

	// Step 3: Encrypt only new items via Vault
	newCount := 0
	failedCount := 0

	if len(pending) > 0 {
		batchInput := make([]map[string]interface{}, len(pending))
		for i, p := range pending {
			entry := map[string]interface{}{
				"plaintext": base64.StdEncoding.EncodeToString([]byte(p.Plaintext)),
			}
			if req.ContextStr != "" {
				entry["context"] = base64.StdEncoding.EncodeToString([]byte(req.ContextStr))
			}
			batchInput[i] = entry
		}

		path := fmt.Sprintf("transit/encrypt/%s", req.KeyName)
		data := map[string]interface{}{
			"batch_input": batchInput,
		}

		secret, err := vault.Client.Logical().Write(path, data)
		if err != nil || secret == nil {
			// Mark all pending as failed
			for _, p := range pending {
				results[p.OrigIndex] = BatchResultItem{
					Index:     p.OrigIndex,
					Plaintext: p.Plaintext,
					Status:    "failed",
				}
				failedCount++
			}
		} else {
			// Extract results
			batchResults, _ := secret.Data["batch_results"].([]interface{})
			for i, p := range pending {
				if i < len(batchResults) {
					if m, ok := batchResults[i].(map[string]interface{}); ok {
						if ct, ok := m["ciphertext"].(string); ok {
							results[p.OrigIndex] = BatchResultItem{
								Index:      p.OrigIndex,
								Plaintext:  p.Plaintext,
								Ciphertext: ct,
								Status:     "encrypted",
							}
							newCount++

							// Save to DB for future idempotency
							database.DB.Create(&models.EncryptedRecord{
								PlaintextHash: p.Hash,
								KeyName:       req.KeyName,
								Ciphertext:    ct,
							})
							continue
						}
					}
				}
				// If we reach here, this item failed
				results[p.OrigIndex] = BatchResultItem{
					Index:     p.OrigIndex,
					Plaintext: p.Plaintext,
					Status:    "failed",
				}
				failedCount++
			}
		}
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	if newCount > 0 {
		utils.LogAudit(uid, "encrypt-batch", req.KeyName, c.ClientIP())
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    results,
		"summary": gin.H{
			"total":     len(req.Plaintexts),
			"cached":    cachedCount,
			"encrypted": newCount,
			"failed":    failedCount,
		},
	})
}

type DecryptBatchRequest struct {
	Ciphertexts []string `json:"ciphertexts" binding:"required"`
	KeyName     string   `json:"key_name" binding:"required"`
	ContextStr  string   `json:"context,omitempty"`
}

func DecryptBatch(c *gin.Context) {
	var req DecryptBatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Build batch_input for Vault
	batchInput := make([]map[string]interface{}, len(req.Ciphertexts))
	for i, ct := range req.Ciphertexts {
		entry := map[string]interface{}{
			"ciphertext": ct,
		}
		if req.ContextStr != "" {
			entry["context"] = base64.StdEncoding.EncodeToString([]byte(req.ContextStr))
		}
		batchInput[i] = entry
	}

	path := fmt.Sprintf("transit/decrypt/%s", req.KeyName)
	data := map[string]interface{}{
		"batch_input": batchInput,
	}

	secret, err := vault.Client.Logical().Write(path, data)
	if err != nil || secret == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Batch decryption failed", "details": err.Error()})
		return
	}

	// Extract plaintexts from batch_results
	results := []string{}
	if batchResults, ok := secret.Data["batch_results"].([]interface{}); ok {
		for _, item := range batchResults {
			if m, ok := item.(map[string]interface{}); ok {
				if encoded, ok := m["plaintext"].(string); ok {
					decoded, err := base64.StdEncoding.DecodeString(encoded)
					if err == nil {
						results = append(results, string(decoded))
					}
				}
			}
		}
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "decrypt-batch", req.KeyName, c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    results,
		"count":   len(results),
	})
}
