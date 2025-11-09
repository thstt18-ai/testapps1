
#!/bin/bash
set -e

echo "🔍 Validating environment..."

REQUIRED_VARS=(
    "CONVERTAPI_TOKEN"
    "RAPID_SECRET"
    "TELEGRAM_BOT_TOKEN"
    "TELEGRAM_CHAT_ID"
    "RAPIDAPI_API_KEY"
)

OPTIONAL_VARS=(
    "GRAFANA_URL"
    "KUBECONFIG"
)

errors=0

for var in "${REQUIRED_VARS[@]}"; do
    if [ -z "${!var}" ]; then
        echo "❌ Missing required: $var"
        errors=$((errors + 1))
    else
        echo "✅ Found: $var"
    fi
done

for var in "${OPTIONAL_VARS[@]}"; do
    if [ -z "${!var}" ]; then
        echo "⚠️  Optional not set: $var"
    else
        echo "✅ Found: $var"
    fi
done

if [ $errors -gt 0 ]; then
    echo ""
    echo "❌ Missing $errors required environment variable(s)"
    echo "Set them in Replit Secrets or .env file"
    exit 1
fi

echo ""
echo "✅ Environment validation passed"
