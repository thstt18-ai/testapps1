
.PHONY: build run test clean docker deploy check-env tag-patch prod-up smoke destroy

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "v1.1.0")
DOCKER_IMAGE ?= ghcr.io/$(shell git config user.name || echo "your-org")/rapidgate

build:
	@echo "Building rapidgate $(VERSION)..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w -X rapidgate/internal/version.Version=$(VERSION)" -o bin/rapidgate cmd/rapidgate/main.go
	@echo "Build complete: bin/rapidgate"

run: clean-port build
	./bin/rapidgate

clean-port:
	@bash scripts/cleanup-ports.sh || true
	@pkill -9 rapidgate || true
	@sleep 1

test:
	go test -v ./...

clean:
	rm -rf bin/

docker:
	docker build -t $(DOCKER_IMAGE):$(VERSION) -t $(DOCKER_IMAGE):latest -f build/Dockerfile .

deploy:
	kubectl apply -f build/k8s/

tidy:
	go mod tidy

fmt:
	go fmt ./...

vet:
	go vet ./...

# Pre-flight environment checks
check-env:
	@echo "🔍 Checking required environment variables..."
	@errors=0; \
	check_var() { \
		if [ -z "$${!1}" ]; then \
			echo "❌ Missing: $$1"; \
			errors=$$((errors + 1)); \
		else \
			echo "✅ Found: $$1"; \
		fi \
	}; \
	check_var CONVERTAPI_TOKEN; \
	check_var RAPID_SECRET; \
	check_var TELEGRAM_BOT_TOKEN; \
	check_var TELEGRAM_CHAT_ID; \
	check_var RAPIDAPI_API_KEY; \
	if [ $$errors -gt 0 ]; then \
		echo ""; \
		echo "❌ Missing $$errors required environment variable(s)"; \
		exit 1; \
	fi; \
	echo ""; \
	echo "✅ All required environment variables are set"

# Git tag and changelog generation
tag-patch:
	@echo "🏷️  Bumping patch version..."
	@current=$$(git describe --tags --abbrev=0 2>/dev/null || echo "v1.1.0"); \
	new=$$(echo $$current | awk -F. '{$$NF = $$NF + 1;} 1' | sed 's/ /./g'); \
	echo "Current: $$current → New: $$new"; \
	git tag -a $$new -m "Release $$new"; \
	git push origin $$new; \
	echo "✅ Tagged and pushed $$new"

# Smoke tests
smoke:
	@echo "🧪 Running smoke tests..."
	@./scripts/smoke-test.sh

# Cost guard - check and scale down if needed
cost-guard:
	@echo "💰 Checking ConvertAPI costs..."
	@./scripts/cost-guard.sh

# Lock RapidAPI plan if approaching limit
lock-plan:
	@echo "🔒 Locking RapidAPI plan..."
	@./scripts/lock-rapidapi-plan.sh

# One-liner production setup
prod-up: check-env build docker
	@echo "🚀 Starting production deployment..."
	@./scripts/prod-up.sh

# Rolling update
rolling-update:
	@echo "♻️  Performing rolling update..."
	kubectl set image deployment/rapidgate gate=$(DOCKER_IMAGE):$(VERSION)
	kubectl rollout status deployment/rapidgate
	@echo "✅ Rolling update complete"

# Rollback
rollback:
	@echo "⏪ Rolling back deployment..."
	kubectl rollout undo deployment/rapidgate
	kubectl rollout status deployment/rapidgate
	@echo "✅ Rollback complete"

# Destroy everything
destroy:
	@echo "💥 Destroying all resources..."
	@./scripts/destroy.sh

# Determine A/B test winner
price-winner:
	@echo "🏆 Determining price winner..."
	@./scripts/price-winner.sh

# Start A/B test
ab-test:
	@echo "🧪 Starting A/B price test..."
	@echo "Testing \$0.01 vs \$0.012 with 10% traffic to higher price"
	@echo "Run 'make price-winner' after 7 days to determine winner"

# Generate Grafana dashboard
grafana-dashboard:
	@echo "📊 Generating Grafana dashboard..."
	@./scripts/generate-grafana-dashboard.sh > monitoring/grafana-dashboard.json
	@echo "✅ Dashboard saved to monitoring/grafana-dashboard.json"
