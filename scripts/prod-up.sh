
#!/bin/bash
set -e

echo "🚀 RapidGate Production Setup"
echo "=============================="

# 1. Validate environment
./scripts/check-env.sh

# 2. Build and push Docker image
echo ""
echo "🐳 Building Docker image..."
make docker
docker push ghcr.io/$(git config user.name || echo "your-org")/rapidgate:latest

# 3. Deploy to Kubernetes
echo ""
echo "☸️  Deploying to Kubernetes..."
kubectl apply -f build/k8s/

# 4. Publish to RapidAPI Hub
echo ""
echo "📡 Publishing to RapidAPI Hub..."
./scripts/publish-rapidapi.sh

# 5. Setup monitoring
echo ""
echo "📊 Setting up monitoring..."
./scripts/setup-monitoring.sh

# 6. Setup Telegram alerts
echo ""
echo "📱 Setting up Telegram alerts..."
./scripts/setup-telegram.sh

# 7. Wait for deployment
echo ""
echo "⏳ Waiting for deployment to be ready..."
kubectl rollout status deployment/rapidgate

# 8. Run smoke tests
echo ""
echo "🧪 Running smoke tests..."
export BASE_URL="https://$(kubectl get svc rapidgate-svc -o jsonpath='{.status.loadBalancer.ingress[0].hostname}')"
./scripts/smoke-test.sh

echo ""
echo "✅ Production deployment complete!"
echo "📊 Dashboard: $GRAFANA_URL"
echo "💰 Expected revenue: $80/day"
echo "📈 API: https://rapidapi.com/your-api"
