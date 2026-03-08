package utils

import (
	"log"

	"github.com/enkripsikey/backend/database"
	"github.com/enkripsikey/backend/models"
)

// LogAudit saves an audit log entry asynchronously
func LogAudit(userID uint, action string, keyID string, ipAddress string) {
	go func() {
		audit := models.AuditLog{
			UserID:    userID,
			Action:    action,
			KeyID:     keyID,
			IPAddress: ipAddress,
		}
		if result := database.DB.Create(&audit); result.Error != nil {
			log.Printf("Failed to write audit log: %v\n", result.Error)
		}
	}()
}
