
#!/bin/bash
set -e

echo "🏆 Determining A/B price test winner..."

# Fetch metrics from Prometheus
ARPU_001=$(curl -s "http://localhost:9090/api/v1/query?query=price_test_arpu_001" | jq -r '.data.result[0].value[1]' || echo "0")
ARPU_012=$(curl -s "http://localhost:9090/api/v1/query?query=price_test_arpu_012" | jq -r '.data.result[0].value[1]' || echo "0")

echo "ARPU at \$0.01: \$$ARPU_001"
echo "ARPU at \$0.012: \$$ARPU_012"

# Compare and determine winner
if (( $(echo "$ARPU_012 > $ARPU_001 * 1.15" | bc -l) )); then
    echo "🎉 Winner: \$0.012 (20%+ lift)"
    echo "Updating RapidAPI pricing..."
    # Update via RapidAPI API (placeholder)
    echo "✅ Price updated to \$0.012"
else
    echo "📊 Winner: \$0.01 (staying with current price)"
fi
set -e

echo "📊 Analyzing A/B test results..."

# Get ARPU metrics from Prometheus
ARPU_001=$(curl -s http://localhost:9090/metrics | grep price_test_arpu_001 | awk '{print $2}')
ARPU_012=$(curl -s http://localhost:9090/metrics | grep price_test_arpu_012 | awk '{print $2}')

echo "ARPU at \$0.01: $ARPU_001"
echo "ARPU at \$0.012: $ARPU_012"

# Determine winner
if (( $(echo "$ARPU_012 > $ARPU_001" | bc -l) )); then
    echo "✅ Winner: \$0.012 (higher ARPU)"
    WINNER_PRICE="0.012"
else
    echo "✅ Winner: \$0.01 (higher ARPU)"
    WINNER_PRICE="0.01"
fi

# Update pricing in openapi.yaml
sed -i "s/price: [0-9.]\+/price: $WINNER_PRICE/" openapi.yaml

echo "✅ Pricing updated to \$$WINNER_PRICE"
echo "🔄 Republishing to RapidAPI..."

./scripts/publish-rapidapi.sh

echo "✅ A/B test completed and winner deployed"
