
#!/bin/bash
set -e

echo "📊 Setting up monitoring..."

# Generate Grafana dashboard JSON
cat > monitoring/grafana-dashboard.json << 'EOF'
{
  "dashboard": {
    "title": "RapidGate Production Metrics",
    "panels": [
      {
        "title": "Daily Revenue",
        "targets": [{
          "expr": "sum(convertapi_requests_total{status=\"200\"}) * 0.008"
        }]
      },
      {
        "title": "Request Rate",
        "targets": [{
          "expr": "rate(http_requests_total[5m])"
        }]
      },
      {
        "title": "Error Rate",
        "targets": [{
          "expr": "rate(http_errors_total[5m])"
        }]
      },
      {
        "title": "Rate Limit Hits",
        "targets": [{
          "expr": "rate(rate_limit_hits_total[5m])"
        }]
      }
    ]
  }
}
EOF

echo "✅ Grafana dashboard configuration created"

# Setup Prometheus ServiceMonitor if not exists
kubectl apply -f build/k8s/servicemonitor.yaml

echo "✅ Monitoring setup complete"
#!/bin/bash
set -e

echo "📊 Setting up monitoring..."

# Apply Prometheus ServiceMonitor
kubectl apply -f build/k8s/servicemonitor.yaml

# Import Grafana dashboard
if [ -n "$GRAFANA_URL" ]; then
    curl -X POST "$GRAFANA_URL/api/dashboards/db" \
        -H "Content-Type: application/json" \
        -d @build/grafana/dashboard.json || echo "⚠️  Manual dashboard import needed"
fi

echo "✅ Monitoring configured"
echo "📊 Prometheus: http://localhost:9090"
echo "📈 Grafana: $GRAFANA_URL"
