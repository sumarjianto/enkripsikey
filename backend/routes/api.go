package routes

import (
	"github.com/enkripsikey/backend/controllers"
	"github.com/enkripsikey/backend/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		// Public routes
		api.POST("/login", controllers.Login)
		api.GET("/health", controllers.GetSystemHealth)

		protected := api.Group("/")
		protected.Use(middleware.JWTAuth())
		{
			// Encryption
			protected.POST("/encrypt", controllers.Encrypt)
			protected.POST("/decrypt", controllers.Decrypt)
			protected.POST("/encrypt-batch", controllers.EncryptBatch)
			protected.POST("/decrypt-batch", controllers.DecryptBatch)
			protected.POST("/datakey", controllers.GenerateDataKey)
			protected.POST("/rewrap", controllers.Rewrap)

			// Keys definition
			protected.GET("/keys", controllers.ListKeys)
			protected.POST("/keys/create", controllers.CreateKey)
			protected.POST("/keys/rotate", controllers.RotateKey)
			protected.GET("/keys/public/:keyName", controllers.GetPublicKey)
			protected.GET("/keys/backup/:keyName", controllers.BackupKey)
			protected.GET("/keys/backup-all", controllers.BulkBackupKeys)
			protected.POST("/keys/restore", controllers.RestoreKey)
			protected.POST("/keys/restore-bulk", controllers.BulkRestoreKeys)

			// Anonymization / Tokenization
			protected.POST("/tokenize", controllers.Tokenize)
			protected.POST("/detokenize", controllers.Detokenize)

			// Data Masking
			protected.POST("/mask", controllers.Mask)
			protected.POST("/mask-batch", controllers.MaskBatch)

			// Signatures
			protected.POST("/sign", controllers.Sign)
			protected.POST("/verify", controllers.VerifySignature)

			// Admin APIs
			protected.GET("/users", controllers.GetUsers)
			protected.POST("/users", controllers.CreateUser)
			protected.DELETE("/users/:id", controllers.DeleteUser)
			protected.PUT("/users/:id/password", controllers.ChangePassword)
			protected.GET("/audit-logs", controllers.GetAuditLogs)
			protected.GET("/dashboard-stats", controllers.GetDashboardStats)
			protected.GET("/encryption-traffic", controllers.GetEncryptionTraffic)
		}
	}
}
