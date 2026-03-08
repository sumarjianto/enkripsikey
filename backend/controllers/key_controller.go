package controllers

import (
	"fmt"
	"net/http"

	"github.com/enkripsikey/backend/utils"
	"github.com/enkripsikey/backend/vault"
	"github.com/gin-gonic/gin"
)

func ListKeys(c *gin.Context) {
	secret, err := vault.Client.Logical().List("transit/keys")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to list keys", "details": err.Error()})
		return
	}

	keys := []string{}
	if secret != nil && secret.Data["keys"] != nil {
		if keyList, ok := secret.Data["keys"].([]interface{}); ok {
			for _, k := range keyList {
				keys = append(keys, k.(string))
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": keys})
}

type CreateKeyRequest struct {
	KeyName string `json:"key_name" binding:"required"`
	Derived bool   `json:"derived,omitempty"`
	Type    string `json:"type,omitempty"`
}

type RotateKeyRequest struct {
	KeyName string `json:"key_name" binding:"required"`
}

func CreateKey(c *gin.Context) {
	var req CreateKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	path := fmt.Sprintf("transit/keys/%s", req.KeyName)
	data := map[string]interface{}{}

	if req.Derived {
		data["derived"] = true
	}
	if req.Type != "" {
		data["type"] = req.Type
	}
	// MAKE SURE KEY IS EXPORTABLE FOR BACKUPS
	data["exportable"] = true
	data["allow_plaintext_backup"] = true

	secret, err := vault.Client.Logical().Write(path, data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Key creation failed", "details": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "create-key", req.KeyName, c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Key created in Vault",
		"data":    secret,
	})
}

func RotateKey(c *gin.Context) {
	var req RotateKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	path := fmt.Sprintf("transit/keys/%s/rotate", req.KeyName)
	secret, err := vault.Client.Logical().Write(path, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Key rotation failed", "details": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "rotate-key", req.KeyName, c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Key rotated successfully",
		"data":    secret,
	})
}

func GetPublicKey(c *gin.Context) {
	keyName := c.Param("keyName")
	if keyName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "keyName is required as parameter"})
		return
	}

	path := fmt.Sprintf("transit/keys/%s", keyName)
	secret, err := vault.Client.Logical().Read(path)
	if err != nil || secret == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to get public key", "details": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "get-public-key", keyName, c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    secret.Data,
	})
}

func BackupKey(c *gin.Context) {
	keyName := c.Param("keyName")
	if keyName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "keyName is required as parameter"})
		return
	}

	path := fmt.Sprintf("transit/backup/%s", keyName)
	secret, err := vault.Client.Logical().Read(path)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to read backup from Vault", "details": err.Error()})
		return
	}
	if secret == nil || secret.Data == nil || secret.Data["backup"] == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to backup key. Ensure the key was created with 'exportable: true'."})
		return
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "backup-key", keyName, c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    secret.Data["backup"],
	})
}

func BulkBackupKeys(c *gin.Context) {
	// 1. Get List of all keys
	listSecret, err := vault.Client.Logical().List("transit/keys")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to list keys for bulk backup", "details": err.Error()})
		return
	}

	var backups []map[string]string
	if listSecret != nil && listSecret.Data["keys"] != nil {
		if keyList, ok := listSecret.Data["keys"].([]interface{}); ok {
			for _, k := range keyList {
				keyName := k.(string)
				path := fmt.Sprintf("transit/backup/%s", keyName)
				backupSecret, err := vault.Client.Logical().Read(path)

				// If failed to backup a specific key, we just skip or log and continue to the next
				if err == nil && backupSecret != nil && backupSecret.Data["backup"] != nil {
					backups = append(backups, map[string]string{
						"key_name": keyName,
						"backup":   backupSecret.Data["backup"].(string),
					})
				}
			}
		}
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "bulk-backup-keys", "all-keys", c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    backups,
	})
}

type RestoreKeyRequest struct {
	KeyName string `json:"key_name" binding:"required"`
	Backup  string `json:"backup" binding:"required"`
}

func RestoreKey(c *gin.Context) {
	var req RestoreKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	// 1. Validasi apakah Key sudah ada untuk mencegah replacement/penimpaan
	listSecret, err := vault.Client.Logical().List("transit/keys")
	if err == nil && listSecret != nil && listSecret.Data["keys"] != nil {
		if keyList, ok := listSecret.Data["keys"].([]interface{}); ok {
			for _, k := range keyList {
				if k.(string) == req.KeyName {
					c.JSON(http.StatusConflict, gin.H{
						"success": false,
						"error":   fmt.Sprintf("Key '%s' already exists. Restore aborted to prevent overwriting.", req.KeyName),
					})
					return
				}
			}
		}
	}

	// 2. Jika aman (tidak ada), lanjukan proses Restore Key
	path := fmt.Sprintf("transit/restore/%s", req.KeyName)
	data := map[string]interface{}{
		"backup": req.Backup,
	}

	secret, err := vault.Client.Logical().Write(path, data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to restore key. The backup material might be invalid or corrupted.",
			"details": err.Error(),
		})
		return
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "restore-key", req.KeyName, c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Key restored successfully to Vault",
		"data":    secret,
	})
}

type BulkRestoreRequest struct {
	Keys []RestoreKeyRequest `json:"keys" binding:"required"`
}

func BulkRestoreKeys(c *gin.Context) {
	var req BulkRestoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}

	// 1. Get current keys to check for duplicates
	existingKeys := make(map[string]bool)
	listSecret, err := vault.Client.Logical().List("transit/keys")
	if err == nil && listSecret != nil && listSecret.Data["keys"] != nil {
		if keyList, ok := listSecret.Data["keys"].([]interface{}); ok {
			for _, k := range keyList {
				existingKeys[k.(string)] = true
			}
		}
	}

	restoredCount := 0
	skippedCount := 0

	for _, item := range req.Keys {
		// Pengecekan duplikat sebelum restore
		if existingKeys[item.KeyName] {
			skippedCount++
			continue
		}

		path := fmt.Sprintf("transit/restore/%s", item.KeyName)
		data := map[string]interface{}{
			"backup": item.Backup,
		}

		_, err := vault.Client.Logical().Write(path, data)
		if err == nil {
			restoredCount++
			existingKeys[item.KeyName] = true // add to existing for the next item check
		} else {
			skippedCount++ // consider errors as skipped
		}
	}

	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}
	utils.LogAudit(uid, "bulk-restore-keys", fmt.Sprintf("restored:%d, skipped:%d", restoredCount, skippedCount), c.ClientIP())

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": fmt.Sprintf("Bulk restore completed. Restored %d keys, skipped %d keys.", restoredCount, skippedCount),
		"data": map[string]int{
			"restored": restoredCount,
			"skipped":  skippedCount,
		},
	})
}
