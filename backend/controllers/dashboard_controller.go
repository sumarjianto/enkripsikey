package controllers

import (
	"net/http"
	"time"

	"github.com/enkripsikey/backend/database"
	"github.com/enkripsikey/backend/models"
	"github.com/enkripsikey/backend/vault"
	"github.com/gin-gonic/gin"
)

// GetDashboardStats returns Vault sealed status, today's crypto ops, and total tokens
func GetDashboardStats(c *gin.Context) {
	stats := gin.H{}

	// 1. Vault Health
	vaultStatus, err := vault.Client.Sys().Health()
	if err != nil {
		stats["vault_online"] = false
		stats["vault_sealed"] = true
	} else {
		stats["vault_online"] = true
		stats["vault_sealed"] = vaultStatus.Sealed
	}

	// 2. Today's cryptographic operations
	var todayOps int64
	today := time.Now().Truncate(24 * time.Hour)
	database.DB.Model(&models.AuditLog{}).
		Where("created_at >= ?", today).
		Where("action IN ?", []string{"encrypt", "decrypt", "encrypt-batch", "decrypt-batch", "generate-data-key", "rewrap"}).
		Count(&todayOps)
	stats["today_operations"] = todayOps

	// 3. Total secure tokens
	var totalTokens int64
	database.DB.Model(&models.Token{}).Count(&totalTokens)
	stats["total_tokens"] = totalTokens

	// 4. DB status
	db, dbErr := database.DB.DB()
	stats["db_online"] = dbErr == nil && db.Ping() == nil

	c.JSON(http.StatusOK, stats)
}

// GetEncryptionTraffic returns 7-day encrypt vs decrypt grouped counts
func GetEncryptionTraffic(c *gin.Context) {
	type DayCount struct {
		Date  string `json:"date"`
		Count int    `json:"count"`
	}

	sevenDaysAgo := time.Now().AddDate(0, 0, -6).Truncate(24 * time.Hour)

	// Encryptions
	var encrypts []DayCount
	database.DB.Model(&models.AuditLog{}).
		Select("DATE_FORMAT(created_at, '%Y-%m-%d') as date, COUNT(*) as count").
		Where("created_at >= ?", sevenDaysAgo).
		Where("action IN ?", []string{"encrypt", "encrypt-batch", "generate-data-key"}).
		Group("DATE_FORMAT(created_at, '%Y-%m-%d')").
		Order("date ASC").
		Scan(&encrypts)

	// Decryptions
	var decrypts []DayCount
	database.DB.Model(&models.AuditLog{}).
		Select("DATE_FORMAT(created_at, '%Y-%m-%d') as date, COUNT(*) as count").
		Where("created_at >= ?", sevenDaysAgo).
		Where("action IN ?", []string{"decrypt", "decrypt-batch", "rewrap"}).
		Group("DATE_FORMAT(created_at, '%Y-%m-%d')").
		Order("date ASC").
		Scan(&decrypts)

	// Build 7-day labels
	labels := make([]string, 7)
	encryptData := make([]int, 7)
	decryptData := make([]int, 7)

	encryptMap := make(map[string]int)
	for _, e := range encrypts {
		encryptMap[e.Date] = e.Count
	}
	decryptMap := make(map[string]int)
	for _, d := range decrypts {
		decryptMap[d.Date] = d.Count
	}

	for i := 0; i < 7; i++ {
		day := time.Now().AddDate(0, 0, -6+i).Format("2006-01-02")
		labels[i] = time.Now().AddDate(0, 0, -6+i).Format("Jan 02")
		if v, ok := encryptMap[day]; ok {
			encryptData[i] = v
		}
		if v, ok := decryptMap[day]; ok {
			decryptData[i] = v
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"labels":   labels,
		"encrypts": encryptData,
		"decrypts": decryptData,
	})
}
