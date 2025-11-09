
package finops

import (
	"math/rand"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/rs/zerolog/log"
)

var (
	priceTestARPU001 = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "price_test_arpu_001",
		Help: "ARPU for $0.01 price point",
	})
	
	priceTestARPU012 = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "price_test_arpu_012",
		Help: "ARPU for $0.012 price point",
	})
)

type ABTest struct {
	testStartTime time.Time
	testDuration  time.Duration
	
	// Price A: $0.01
	callsA    *atomic.Int64
	revenueA  *atomic.Int64
	
	// Price B: $0.012
	callsB    *atomic.Int64
	revenueB  *atomic.Int64
	
	testPercentage int // 10% для B
}

func NewABTest(duration time.Duration, testPercentage int) *ABTest {
	ab := &ABTest{
		testStartTime:  time.Now(),
		testDuration:   duration,
		testPercentage: testPercentage,
		callsA:         &atomic.Int64{},
		revenueA:       &atomic.Int64{},
		callsB:         &atomic.Int64{},
		revenueB:       &atomic.Int64{},
	}
	
	go ab.updateMetrics()
	
	return ab
}

func (ab *ABTest) GetPriceVariant() (price int64, variant string) {
	// 10% traffic to variant B
	if rand.Intn(100) < ab.testPercentage {
		return 120, "B" // $0.012 in cents
	}
	return 100, "A" // $0.01 in cents
}

func (ab *ABTest) RecordCall(variant string, price int64) {
	if variant == "B" {
		ab.callsB.Add(1)
		ab.revenueB.Add(price)
	} else {
		ab.callsA.Add(1)
		ab.revenueA.Add(price)
	}
}

func (ab *ABTest) updateMetrics() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	
	for range ticker.C {
		callsA := ab.callsA.Load()
		revenueA := ab.revenueA.Load()
		callsB := ab.callsB.Load()
		revenueB := ab.revenueB.Load()
		
		if callsA > 0 {
			priceTestARPU001.Set(float64(revenueA) / float64(callsA) / 100)
		}
		
		if callsB > 0 {
			priceTestARPU012.Set(float64(revenueB) / float64(callsB) / 100)
		}
	}
}

func (ab *ABTest) GetWinner() (winner string, arpuA, arpuB float64) {
	callsA := ab.callsA.Load()
	revenueA := ab.revenueA.Load()
	callsB := ab.callsB.Load()
	revenueB := ab.revenueB.Load()
	
	if callsA > 0 {
		arpuA = float64(revenueA) / float64(callsA) / 100
	}
	
	if callsB > 0 {
		arpuB = float64(revenueB) / float64(callsB) / 100
	}
	
	if arpuB > arpuA {
		winner = "B ($0.012)"
	} else {
		winner = "A ($0.01)"
	}
	
	log.Info().
		Float64("arpu_a", arpuA).
		Float64("arpu_b", arpuB).
		Str("winner", winner).
		Msg("A/B test results")
	
	return winner, arpuA, arpuB
}
