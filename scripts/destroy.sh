
#!/bin/bash
set -e

echo "💥 Destroying RapidGate resources..."

# Delete Kubernetes resources
echo "Deleting Kubernetes deployment..."
kubectl delete -f build/k8s/ --ignore-not-found=true

# Remove Docker images
echo "Removing Docker images..."
docker rmi ghcr.io/$(git config user.name || echo "your-org")/rapidgate:latest || true

# Delete Grafana dashboard
echo "Cleaning up monitoring..."
rm -f monitoring/grafana-dashboard.json

# Remove Telegram webhook
echo "Removing Telegram alerts..."
curl -s -X POST "https://api.telegram.org/bot${TELEGRAM_BOT_TOKEN}/deleteWebhook" || true

echo "✅ All resources destroyed"
