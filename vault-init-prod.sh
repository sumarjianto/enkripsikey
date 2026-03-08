#!/bin/sh

export VAULT_ADDR="http://vault-kms-prod:8200"

echo "Waiting for Vault to be reachable..."
until curl -sf -o /dev/null "$VAULT_ADDR/v1/sys/health?uninitcode=200&sealedcode=200&standbyok=true" 2>/dev/null; do
  echo "  Vault not ready, retrying in 2s..."
  sleep 2
done
echo "Vault is reachable."

# Check initialization status (curl with full response)
HEALTH=$(curl -s "$VAULT_ADDR/v1/sys/health?uninitcode=200&sealedcode=200&standbyok=true")
INIT_STATUS=$(echo "$HEALTH" | jq -r '.initialized')
SEALED_STATUS=$(echo "$HEALTH" | jq -r '.sealed')

echo "Vault status: initialized=$INIT_STATUS, sealed=$SEALED_STATUS"

if [ "$INIT_STATUS" = "false" ]; then
  echo "Initializing Vault with 1 key share..."
  INIT_RESPONSE=$(curl -s --request PUT \
    --data '{"secret_shares": 1, "secret_threshold": 1}' \
    "$VAULT_ADDR/v1/sys/init")

  UNSEAL_KEY=$(echo "$INIT_RESPONSE" | jq -r '.keys_base64[0]')
  ROOT_TOKEN=$(echo "$INIT_RESPONSE" | jq -r '.root_token')

  if [ -z "$UNSEAL_KEY" ] || [ "$UNSEAL_KEY" = "null" ]; then
    echo "ERROR: Failed to initialize Vault!"
    echo "Response: $INIT_RESPONSE"
    exit 1
  fi

  echo "Saving keys to /vault/keys/..."
  mkdir -p /vault/keys
  echo "$UNSEAL_KEY" > /vault/keys/unseal_key
  echo "$ROOT_TOKEN" > /vault/keys/root_token

  echo "Unsealing Vault..."
  curl -s --request PUT \
    --data "{\"key\": \"$UNSEAL_KEY\"}" \
    "$VAULT_ADDR/v1/sys/unseal" > /dev/null

  echo "Vault initialized and unsealed successfully."

elif [ "$SEALED_STATUS" = "true" ]; then
  echo "Vault is already initialized but sealed."
  if [ -f /vault/keys/unseal_key ]; then
    UNSEAL_KEY=$(cat /vault/keys/unseal_key)
    echo "Unsealing Vault with stored key..."
    curl -s --request PUT \
      --data "{\"key\": \"$UNSEAL_KEY\"}" \
      "$VAULT_ADDR/v1/sys/unseal" > /dev/null
    echo "Vault unsealed."
  else
    echo "ERROR: No unseal key found at /vault/keys/unseal_key!"
    echo "You may need to remove the vault-data-prod volume and re-initialize."
    exit 1
  fi
else
  echo "Vault is already initialized and unsealed."
fi

# Enable transit engine if needed
if [ -f /vault/keys/root_token ]; then
  export VAULT_TOKEN=$(cat /vault/keys/root_token)

  echo "Checking Transit secrets engine..."
  TRANSIT_STATUS=$(vault secrets list -format=json 2>/dev/null | jq -r '."transit/"')
  if [ "$TRANSIT_STATUS" = "null" ]; then
    echo "Enabling Transit secrets engine..."
    vault secrets enable transit
    echo "Transit engine enabled."
  else
    echo "Transit secrets engine already enabled."
  fi
else
  echo "WARNING: No root_token found, skipping Transit engine check."
fi

echo "Vault initialization completed successfully."
touch /vault/keys/init_done
exit 0
