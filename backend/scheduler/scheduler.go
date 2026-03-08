package scheduler

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/enkripsikey/backend/utils"
	"github.com/enkripsikey/backend/vault"
)

// Start initializes the background task for rotating keys
func Start() {
	keysEnv := os.Getenv("AUTO_ROTATE_KEYS")
	if keysEnv == "" {
		log.Println("No AUTO_ROTATE_KEYS configured. Auto-rotation scheduler disabled.")
		return
	}

	keysToRotate := strings.Split(keysEnv, ",")
	intervalStr := os.Getenv("AUTO_ROTATE_INTERVAL")
	if intervalStr == "" {
		intervalStr = "720h" // Default 30 days
	}

	interval, err := time.ParseDuration(intervalStr)
	if err != nil {
		log.Printf("Invalid AUTO_ROTATE_INTERVAL %s, defaulting to 720h. Error: %v\n", intervalStr, err)
		interval = 720 * time.Hour
	}

	go func() {
		log.Printf("Starting auto-rotation scheduler for keys: %v every %s\n", keysToRotate, interval)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			<-ticker.C
			rotateKeys(keysToRotate)
		}
	}()
}

func rotateKeys(keys []string) {
	for _, keyName := range keys {
		keyName = strings.TrimSpace(keyName)
		if keyName == "" {
			continue
		}

		path := fmt.Sprintf("transit/keys/%s/rotate", keyName)
		_, err := vault.Client.Logical().Write(path, nil)

		if err != nil {
			log.Printf("Failed to auto-rotate key '%s': %v\n", keyName, err)
		} else {
			log.Printf("Successfully auto-rotated key '%s'\n", keyName)
			// Log as system user (ID 0 / unauthenticated)
			utils.LogAudit(0, "rotate-key-auto", keyName, "127.0.0.1")
		}
	}
}
