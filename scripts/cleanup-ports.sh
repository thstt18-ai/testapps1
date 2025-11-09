
#!/bin/bash
set -e

echo "🔍 Checking port 5000..."

# Find process using port 5000 (works without lsof)
PID=$(ss -tlnp 2>/dev/null | grep ':5000' | grep -oP 'pid=\K[0-9]+' | head -1 || true)

if [ -z "$PID" ]; then
    # Try alternative method with fuser
    PID=$(fuser 5000/tcp 2>/dev/null || true)
fi

if [ -n "$PID" ]; then
    echo "⚠️  Port 5000 is used by process $PID"
    echo "🛑 Killing process..."
    kill -9 $PID 2>/dev/null || true
    sleep 1
    echo "✅ Port 5000 is now free"
else
    echo "✅ Port 5000 is already free"
fi
