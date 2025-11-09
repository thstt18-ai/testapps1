
#!/bin/bash
set -e

# Check ConvertAPI usage from metrics
DAILY_COST=$(curl -s http://localhost:9090/metrics | grep convertapi_requests_total | awk '{sum+=$2} END {print sum*0.002}')

THRESHOLD=20

if (( $(echo "$DAILY_COST > $THRESHOLD" | bc -l) )); then
    echo "⚠️  Daily cost ($DAILY_COST) exceeds threshold ($THRESHOLD)"
    echo "🛑 Scaling down deployment..."
    
    kubectl scale deployment rapidgate --replicas=0
    
    # Send Telegram alert
    curl -s -X POST "https://api.telegram.org/bot${TELEGRAM_BOT_TOKEN}/sendMessage" \
        -d chat_id="${TELEGRAM_CHAT_ID}" \
        -d text="🚨 RapidGate scaled down due to cost limit: \$$DAILY_COST > \$$THRESHOLD"
    
    exit 1
else
    echo "✅ Daily cost: \$$DAILY_COST (within limit)"
fi
