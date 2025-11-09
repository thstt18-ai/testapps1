package web

import (
	"encoding/json"
	"sync"

	"github.com/valyala/fasthttp"
	"rapidgate/internal/config"
	"rapidgate/internal/metrics"
)

type UI struct {
	config  *config.Config
	metrics *metrics.Metrics
	mu      sync.RWMutex
	secret  string // Added to store the secret locally for the UI handler
}

func NewUI(cfg *config.Config, m *metrics.Metrics) *UI {
	return &UI{
		config:  cfg,
		metrics: m,
		secret:  cfg.RapidSecret, // Initialize with the secret from config
	}
}

func (ui *UI) HandleDashboard(ctx *fasthttp.RequestCtx) {
	html := `<!DOCTYPE html>
<html>
<head>
    <title>RapidGate Dashboard</title>
    <style>
        body { font-family: Arial; margin: 20px; background: #f5f5f5; }
        .container { max-width: 1200px; margin: 0 auto; background: white; padding: 20px; border-radius: 8px; }
        h1 { color: #333; }
        .stats { display: grid; grid-template-columns: repeat(auto-fit, minmax(250px, 1fr)); gap: 20px; margin: 20px 0; }
        .stat-card { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 20px; border-radius: 8px; }
        .stat-label { opacity: 0.9; font-size: 14px; }
        .stat-value { font-size: 32px; font-weight: bold; margin: 10px 0; }
        .config-form { margin: 20px 0; padding: 20px; background: #f9f9f9; border-radius: 8px; }
        .form-group { margin-bottom: 15px; }
        label { display: block; margin-bottom: 5px; font-weight: bold; color: #333; }
        input[type="text"], input[type="password"] { width: 100%; max-width: 500px; padding: 8px; border: 1px solid #ddd; border-radius: 4px; }
        button { background: #667eea; color: white; padding: 10px 20px; border: none; border-radius: 4px; cursor: pointer; margin-right: 10px; }
        button:hover { background: #764ba2; }
        .success { color: #28a745; margin-top: 10px; }
        .error { color: #dc3545; margin-top: 10px; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🚀 RapidGate Dashboard</h1>

        <div class="stats">
            <div class="stat-card">
                <div class="stat-label">Total Requests</div>
                <div class="stat-value" id="requests">0</div>
            </div>
            <div class="stat-card">
                <div class="stat-label">Errors</div>
                <div class="stat-value" id="errors">0</div>
            </div>
            <div class="stat-card">
                <div class="stat-label">Rate Limit Hits</div>
                <div class="stat-value" id="ratelimits">0</div>
            </div>
            <div class="stat-card">
                <div class="stat-label">Circuit Breaker Trips</div>
                <div class="stat-value" id="breaker">0</div>
            </div>
        </div>

        <div class="config-form">
            <h3>Configuration</h3>

            <div class="form-group">
                <label for="upstreamUrl">Upstream URL</label>
                <input type="text" id="upstreamUrl" placeholder="https://api.example.com" value="` + ui.config.UpstreamURL + `">
            </div>

            <div class="form-group">
                <label for="rapidapiKey">RapidAPI Key</label>
                <input type="password" id="rapidapiKey" placeholder="Enter RapidAPI Key" value="` + ui.config.RapidAPIKey + `">
            </div>

            <div class="form-group">
                <label for="convertapiToken">ConvertAPI Token</label>
                <input type="password" id="convertapiToken" placeholder="Enter ConvertAPI Token" value="` + ui.config.ConvertAPIToken + `">
            </div>

            <div class="form-group">
                <label for="secret">API Secret (X-RapidAPI-Proxy-Secret)</label>
                <input type="text" id="secret" placeholder="Enter new secret" value="` + ui.GetSecret() + `">
            </div>

            <button onclick="updateConfig()">Update Configuration</button>
            <div id="message"></div>
        </div>
    </div>

    <script>
            async function updateConfig() {
                const config = {
                    secret: document.getElementById('secret').value,
                    upstream_url: document.getElementById('upstreamUrl').value,
                    rapidapi_key: document.getElementById('rapidapiKey').value,
                    convertapi_token: document.getElementById('convertapiToken').value
                };

                const msgEl = document.getElementById('message');
                msgEl.textContent = 'Updating...';
                msgEl.className = '';

                try {
                    const response = await fetch('/api/config', {
                        method: 'POST',
                        headers: {'Content-Type': 'application/json'},
                        body: JSON.stringify(config)
                    });

                    if (response.ok) {
                        msgEl.textContent = '✅ Configuration updated successfully';
                        msgEl.className = 'success';
                    } else {
                        msgEl.textContent = '❌ Failed to update configuration';
                        msgEl.className = 'error';
                    }
                } catch (e) {
                    msgEl.textContent = '❌ Error: ' + e.message;
                    msgEl.className = 'error';
                }
            }

            async function loadStats() {
                try {
                    const response = await fetch('/api/stats');
                    const data = await response.json();
                    document.getElementById('requests').textContent = data.requests;
                    document.getElementById('errors').textContent = data.errors;
                    document.getElementById('ratelimits').textContent = data.rate_limits;
                    document.getElementById('breaker').textContent = data.breaker;
                } catch (e) {
                    console.error('Failed to load stats:', e);
                }
            }

            loadStats();
            setInterval(loadStats, 5000);
        </script>
</body>
</html>`

	ctx.SetContentType("text/html; charset=utf-8")
	ctx.SetBodyString(html)
}

func (ui *UI) HandleStats(ctx *fasthttp.RequestCtx) {
	ui.mu.RLock()
	defer ui.mu.RUnlock()
	
	stats := map[string]interface{}{
		"requests":    ui.metrics.GetRequestsTotal(),
		"errors":      ui.metrics.GetErrorsTotal(),
		"rate_limits": ui.metrics.GetRateLimitHits(),
		"breaker":     ui.metrics.GetCircuitBreakerTrips(),
	}

	ctx.Response.Header.Set("Content-Type", "application/json")
	ctx.Response.Header.Set("Cache-Control", "no-cache")
	
	data, err := json.Marshal(stats)
	if err != nil {
		ctx.Error("Failed to marshal stats", fasthttp.StatusInternalServerError)
		return
	}
	ctx.SetBody(data)
}

func (ui *UI) HandleUpdateSecret(ctx *fasthttp.RequestCtx) {
	var req struct {
		Secret string `json:"secret"`
	}

	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		ctx.Error("Invalid request", fasthttp.StatusBadRequest)
		return
	}

	if req.Secret == "" {
		ctx.Error("Secret cannot be empty", fasthttp.StatusBadRequest)
		return
	}

	ui.mu.Lock()
	ui.secret = req.Secret
	ui.mu.Unlock()

	ctx.SetContentType("application/json")
	ctx.SetBodyString(`{"success":true}`)
}

func (ui *UI) HandleUpdateConfig(ctx *fasthttp.RequestCtx) {
	var req struct {
		Secret          string `json:"secret"`
		UpstreamURL     string `json:"upstream_url"`
		RapidAPIKey     string `json:"rapidapi_key"`
		ConvertAPIToken string `json:"convertapi_token"`
	}

	if err := json.Unmarshal(ctx.PostBody(), &req); err != nil {
		ctx.Error("Invalid request", fasthttp.StatusBadRequest)
		return
	}

	ui.mu.Lock()
	if req.Secret != "" {
		ui.secret = req.Secret
	}
	if req.UpstreamURL != "" {
		ui.config.UpstreamURL = req.UpstreamURL
	}
	if req.RapidAPIKey != "" {
		ui.config.RapidAPIKey = req.RapidAPIKey
	}
	if req.ConvertAPIToken != "" {
		ui.config.ConvertAPIToken = req.ConvertAPIToken
	}
	ui.mu.Unlock()

	ctx.Response.Header.Set("Content-Type", "application/json")
	ctx.SetBodyString(`{"success":true}`)
}

func (ui *UI) GetSecret() string {
	ui.mu.RLock()
	defer ui.mu.RUnlock()
	return ui.secret
}