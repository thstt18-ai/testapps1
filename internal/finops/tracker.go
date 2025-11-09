
package finops

import (
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/rs/zerolog/log"
)

var (
	callsTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "finops_calls_total",
		Help: "Total number of billable calls",
	})
	
	earningsTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "finops_earnings_total",
		Help: "Total earnings in USD",
	})
)

type CostTracker struct {
	dailyCalls     *atomic.Int64
	dailyEarnings  *atomic.Int64 // in cents
	costPerCall    int64          // in cents
	maxDailyCost   int64          // in cents
	telegramBot    *TelegramBot
	alertThreshold int64
	lastReset      time.Time
}

func NewCostTracker(costPerCall, maxDailyCost, alertThreshold int64, bot *TelegramBot) *CostTracker {
	ct := &CostTracker{
		dailyCalls:     &atomic.Int64{},
		dailyEarnings:  &atomic.Int64{},
		costPerCall:    costPerCall,
		maxDailyCost:   maxDailyCost,
		telegramBot:    bot,
		alertThreshold: alertThreshold,
		lastReset:      time.Now(),
	}

	go ct.dailyReportLoop()
	go ct.costGuardLoop()

	return ct
}

func (ct *CostTracker) RecordCall() {
	ct.dailyCalls.Add(1)
	ct.dailyEarnings.Add(ct.costPerCall)
	callsTotal.Inc()
	earningsTotal.Add(float64(ct.costPerCall) / 100)

	// Alert if approaching limit
	remaining := ct.alertThreshold - ct.dailyCalls.Load()
	if remaining == 100 && ct.telegramBot != nil {
		ct.telegramBot.SendAlert("⚠️ Only 100 free calls remaining today!")
	}
}

func (ct *CostTracker) GetDailyStats() (calls, earnings int64) {
	return ct.dailyCalls.Load(), ct.dailyEarnings.Load()
}

func (ct *CostTracker) dailyReportLoop() {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	dayCounter := 1

	for range ticker.C {
		calls := ct.dailyCalls.Load()
		earnings := ct.dailyEarnings.Load()

		if ct.telegramBot != nil {
			report := DailyReport{
				Day:       dayCounter,
				Calls:     calls,
				Earned:    float64(earnings) / 100,
				Remaining: ct.alertThreshold - calls,
			}
			
			if err := ct.telegramBot.SendDailyReport(report); err != nil {
				log.Error().Err(err).Msg("Failed to send daily report")
			}
		}

		// Reset counters
		ct.dailyCalls.Store(0)
		ct.dailyEarnings.Store(0)
		ct.lastReset = time.Now()
		dayCounter++
	}
}

func (ct *CostTracker) costGuardLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		earnings := ct.dailyEarnings.Load()
		
		if earnings > ct.maxDailyCost {
			log.Error().
				Int64("earnings", earnings).
				Int64("limit", ct.maxDailyCost).
				Msg("Daily cost limit exceeded")

			if ct.telegramBot != nil {
				ct.telegramBot.SendAlert(
					fmt.Sprintf("🚨 COST LIMIT EXCEEDED!\n\nDaily cost: $%.2f\nLimit: $%.2f\n\nScaling down to 0 replicas...",
						float64(earnings)/100,
						float64(ct.maxDailyCost)/100,
					),
				)
			}

			// Scale down deployment
			exec.Command("kubectl", "scale", "deploy", "rapidgate", "--replicas=0").Run()
		}
	}
}
