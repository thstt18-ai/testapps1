
#!/bin/bash
set -e

echo "📱 Setting up Telegram alerts..."

# Create daily report cron job
cat > /tmp/daily-report.sh << 'EOF'
#!/bin/bash
CALLS=$(curl -s http://localhost:9090/metrics | grep convertapi_requests_total | awk '{print $2}')
REVENUE=$(echo "$CALLS * 0.008" | bc)
LIMIT_LEFT=$((10000 - CALLS))

MESSAGE="📊 RapidGate Daily Report
━━━━━━━━━━━━━━━━━━
📞 Calls: $CALLS
💰 Revenue: \$$REVENUE
⏳ Remaining: $LIMIT_LEFT calls"

curl -s -X POST "https://api.telegram.org/bot${TELEGRAM_BOT_TOKEN}/sendMessage" \
    -d chat_id="${TELEGRAM_CHAT_ID}" \
    -d text="$MESSAGE"
EOF

chmod +x /tmp/daily-report.sh

# Alert if < 100 calls left
if [ "$LIMIT_LEFT" -lt 100 ]; then
    curl -s -X POST "https://api.telegram.org/bot${TELEGRAM_BOT_TOKEN}/sendMessage" \
        -d chat_id="${TELEGRAM_CHAT_ID}" \
        -d text="⚠️ Only $LIMIT_LEFT calls remaining for today!"
fi

echo "✅ Telegram alerts configured"
#!/bin/bash
set -e

echo "📱 Setting up Telegram notifications..."

if [ -z "$TELEGRAM_BOT_TOKEN" ] || [ -z "$TELEGRAM_CHAT_ID" ]; then
    echo "⚠️  TELEGRAM_BOT_TOKEN or TELEGRAM_CHAT_ID not set"
    exit 1
fi

# Test bot connection
curl -s "https://api.telegram.org/bot${TELEGRAM_BOT_TOKEN}/sendMessage" \
    -d chat_id="${TELEGRAM_CHAT_ID}" \
    -d text="✅ RapidGate notifications enabled" > /dev/null

echo "✅ Telegram bot configured"
echo "📱 Test message sent to chat $TELEGRAM_CHAT_ID"
