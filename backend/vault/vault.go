package vault

import (
	"log"
	"os"

	vaultapi "github.com/hashicorp/vault/api"
)

var Client *vaultapi.Client

func Connect() {
	config := vaultapi.DefaultConfig()
	
	vaultAddr := os.Getenv("VAULT_ADDR")
	if vaultAddr != "" {
		config.Address = vaultAddr
	}

	var err error
	Client, err = vaultapi.NewClient(config)
	if err != nil {
		log.Printf("Warning/Error: Failed to configure vault client: %v", err)
		return
	}

	vaultToken := os.Getenv("VAULT_TOKEN")
	if vaultToken != "" {
		Client.SetToken(vaultToken)
	}

	// Test connection
	_, err = Client.Logical().Read("sys/health")
	if err != nil {
		log.Printf("Warning/Error: Failed to connect to Vault (Is it running?): %v", err)
	} else {
		log.Println("Vault connection successful")
	}
}
