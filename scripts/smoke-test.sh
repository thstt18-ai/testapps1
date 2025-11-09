
#!/bin/bash
set -e

BASE_URL="${BASE_URL:-http://0.0.0.0:5000}"
SECRET="${RAPID_SECRET:-qwerty123}"

echo "🧪 Running smoke tests against $BASE_URL"

# Test 1: Health check
echo "Test 1: Health check..."
response=$(curl -s -w "%{http_code}" -o /dev/null "$BASE_URL/ready")
if [ "$response" -eq 200 ]; then
    echo "✅ Health check passed"
else
    echo "❌ Health check failed: HTTP $response"
    exit 1
fi

# Test 2: Valid PDF conversion (need a small test PDF)
echo "Test 2: Valid PDF conversion..."
if [ -f "testdata/test.pdf" ]; then
    response=$(curl -s -w "%{http_code}" -o /tmp/test-output.xlsx \
        -X POST "$BASE_URL/v1/convert" \
        -H "X-RapidAPI-Proxy-Secret: $SECRET" \
        -F "file=@testdata/test.pdf")
    if [ "$response" -eq 200 ]; then
        echo "✅ PDF conversion passed"
    else
        echo "❌ PDF conversion failed: HTTP $response"
        exit 1
    fi
else
    echo "⚠️  Skipping PDF test (testdata/test.pdf not found)"
fi

# Test 3: Oversized file rejection
echo "Test 3: Oversized file rejection..."
dd if=/dev/zero of=/tmp/large.pdf bs=1M count=11 2>/dev/null
response=$(curl -s -w "%{http_code}" -o /dev/null \
    -X POST "$BASE_URL/v1/convert" \
    -H "X-RapidAPI-Proxy-Secret: $SECRET" \
    -F "file=@/tmp/large.pdf")
rm -f /tmp/large.pdf
if [ "$response" -eq 413 ]; then
    echo "✅ Oversized file rejected"
else
    echo "❌ Oversized file test failed: HTTP $response (expected 413)"
    exit 1
fi

# Test 4: Invalid secret
echo "Test 4: Invalid secret..."
response=$(curl -s -w "%{http_code}" -o /dev/null \
    -X POST "$BASE_URL/v1/convert" \
    -H "X-RapidAPI-Proxy-Secret: invalid" \
    -F "file=@testdata/test.png")
if [ "$response" -eq 401 ] || [ "$response" -eq 403 ]; then
    echo "✅ Invalid secret rejected"
else
    echo "❌ Invalid secret test failed: HTTP $response (expected 401/403)"
    exit 1
fi

echo ""
echo "✅ All smoke tests passed!"
