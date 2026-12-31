package simulation

import (
	"context"
	"os"
	"reflect"
	"testing"
	"time"

	"leviathan/internal/domain"
	"leviathan/internal/marketdata"
	"leviathan/internal/risk"
)

func config() domain.Config {
	return domain.Config{Name: "test", Strategy: "momentum", Symbol: "AAPL", Mode: "HISTORICAL_REPLAY", InitialCash: 100000, Quantity: 2, Window: 2, Threshold: 1, Fee: 10, Slippage: 10, MaxOrder: 50000, MaxExposure: 50000, MaxLoss: 20000}
}
func events(prices ...int64) []domain.Event {
	out := []domain.Event{}
	for i, p := range prices {
		out = append(out, domain.Event{Sequence: int64(i + 1), Timestamp: time.Unix(1700000000+int64(i)*60, 0).UTC(), Symbol: "AAPL", Price: p})
	}
	return out
}
func openGate() *risk.Gate { g := risk.NewGate(); g.Set(false); return g }
func TestAccountingAndNextEventCausality(t *testing.T) {
	result, err := Run(context.Background(), config(), events(10000, 10200, 10400, 9800, 9600, 9700), "fixture", openGate())
	if err != nil {
		t.Fatal(err)
	}
	m := result.Metrics
	if m.NetPnL != -1683 || m.GrossPnL != -1600 || m.Fees != 41 || m.Slippage != 42 || m.Equity != 98317 || m.Filled != 2 || m.Expired != 1 || m.Position != 0 {
		t.Fatalf("incorrect exact accounting: %+v", m)
	}
	if m.MaxDrawdown != 1683 {
		t.Fatalf("drawdown %d", m.MaxDrawdown)
	}
	for _, o := range result.Orders {
		if o.Status == "FILLED" && o.FillSequence <= o.SignalSequence {
			t.Fatal("look-ahead fill")
		}
	}
	for _, p := range result.Curve {
		if p.Equity != p.Cash+p.Quantity*p.Price || p.Cash < 0 || p.Quantity < 0 {
			t.Fatal("ledger invariant")
		}
	}
}
func TestFutureEventsDoNotChangeEarlierDecisions(t *testing.T) {
	e := events(10000, 10200, 10400, 9800, 9600, 9700)
	changed := append([]domain.Event{}, e...)
	changed[5].Price = 90000
	a, _ := Run(context.Background(), config(), e, "same", openGate())
	b, _ := Run(context.Background(), config(), changed, "same", openGate())
	if !reflect.DeepEqual(a.Curve[:5], b.Curve[:5]) || !reflect.DeepEqual(a.Orders[:2], b.Orders[:2]) {
		t.Fatal("future input changed prefix")
	}
}
func TestGapRecheckAndStop(t *testing.T) {
	c := config()
	c.MaxOrder = 21000
	a, err := Run(context.Background(), c, events(10000, 10200, 50000, 50001), "fixture", openGate())
	if err != nil {
		t.Fatal(err)
	}
	if a.Metrics.Filled != 0 || a.Metrics.Rejected == 0 {
		t.Fatal("gap exceeded order limit but filled")
	}
	a, err = Run(context.Background(), config(), events(10000, 10200, 10400), "fixture", risk.NewGate())
	if err != nil {
		t.Fatal(err)
	}
	if a.Metrics.Filled != 0 || a.Metrics.Rejected == 0 {
		t.Fatal("stop failed")
	}
}
func TestRiskLimitsAndInvalidMode(t *testing.T) {
	for _, mutate := range []func(*domain.Config){func(c *domain.Config) { c.MaxOrder = 1000 }, func(c *domain.Config) { c.MaxExposure = 1000 }} {
		c := config()
		mutate(&c)
		a, err := Run(context.Background(), c, events(10000, 10200, 10400), "fixture", openGate())
		if err != nil {
			t.Fatal(err)
		}
		if a.Metrics.Filled != 0 || a.Metrics.Rejected == 0 {
			t.Fatal("risk limit bypass")
		}
	}
	c := config()
	c.Mode = "LIVE_TRADING"
	if _, err := Run(context.Background(), c, events(1, 2, 3), "fixture", openGate()); err == nil {
		t.Fatal("live mode accepted")
	}
	c = config()
	c.Symbol = "ES"
	if c.Validate() == nil {
		t.Fatal("futures accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Run(ctx, config(), events(100, 200, 300), "fixture", openGate()); err == nil {
		t.Fatal("cancel ignored")
	}
}
func TestFixtureDeterminismAndAllStrategies(t *testing.T) {
	data, err := os.ReadFile("../../testdata/synthetic-v1.csv")
	if err != nil {
		t.Fatal(err)
	}
	for _, symbol := range []string{"AAPL", "BTC/USD"} {
		for _, strategy := range []string{"momentum", "mean_reversion", "moving_average"} {
			c := config()
			c.Symbol = symbol
			c.Strategy = strategy
			c.InitialCash = 100000000
			c.MaxOrder = 20000000
			c.MaxExposure = 50000000
			c.MaxLoss = 10000000
			e, sha, err := marketdata.Parse(data, symbol)
			if err != nil {
				t.Fatal(err)
			}
			a, err := Run(context.Background(), c, e, sha, openGate())
			if err != nil {
				t.Fatal(err)
			}
			b, err := Run(context.Background(), c, e, sha, openGate())
			if err != nil || a.Hash != b.Hash {
				t.Fatal("nondeterministic replay")
			}
		}
	}
}
func BenchmarkReplay240(b *testing.B) {
	data, _ := os.ReadFile("../../testdata/synthetic-v1.csv")
	e, sha, _ := marketdata.Parse(data, "AAPL")
	c := config()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := Run(context.Background(), c, e, sha, openGate()); err != nil {
			b.Fatal(err)
		}
	}
}
