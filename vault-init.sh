#!/bin/sh

export VAULT_ADDR="http://vault-kms:8200"
export VAULT_TOKEN="root"

echo "Waiting for vault to be ready..."
while ! curl -s $VAULT_ADDR/v1/sys/health | jq -r '.initialized' | grep -q true; do
  sleep 2
done

echo "Vault is ready. Proceeding with configuration..."

# Check if transit is enabled
TRANSIT_STATUS=$(vault secrets list -format=json | jq -r '."transit/"')

if [ "$TRANSIT_STATUS" = "null" ]; then
  echo "Enabling transit secrets engine..."
  vault secrets enable transit
else
  echo "Transit secrets engine already enabled."
fi

# Here we could also create initial keys if necessary
# vault write -f transit/keys/default-key

echo "Vault initialization completed."
exit 0
