
#!/bin/bash
set -e

echo "🔐 Setting up Kubernetes secrets..."

read -p "RapidAPI Proxy Secret: " RAPID_SECRET
read -p "ConvertAPI Token: " CONVERTAPI_TOKEN
read -p "RapidAPI API Key: " RAPIDAPI_KEY
read -p "Telegram Bot Token: " TELEGRAM_TOKEN
read -p "Telegram Chat ID: " TELEGRAM_CHAT_ID

kubectl create secret generic rapidgate-secrets \
  --from-literal=rapid-secret="$RAPID_SECRET" \
  --from-literal=convertapi-token="$CONVERTAPI_TOKEN" \
  --from-literal=rapidapi-key="$RAPIDAPI_KEY" \
  --from-literal=telegram-token="$TELEGRAM_TOKEN" \
  --from-literal=telegram-chat-id="$TELEGRAM_CHAT_ID" \
  --dry-run=client -o yaml | kubectl apply -f -

echo "✅ Secrets configured successfully"
