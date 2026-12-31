package risk

import (
	"fmt"
	"leviathan/internal/domain"
	"sync"
	"sync/atomic"
	"testing"
)

func TestConcurrentReservationsCannotOversubscribe(t *testing.T) {
	r := New(domain.Config{MaxOrder: 1000, MaxExposure: 10000, MaxLoss: 1000})
	var count atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if r.Reserve(fmt.Sprint(i), 1000, 10, 10100, 0, 0) == nil {
				count.Add(1)
			}
		}(i)
	}
	wg.Wait()
	if count.Load() != 10 {
		t.Fatalf("reserved %d, expected 10", count.Load())
	}
}
func TestReservationIdempotencyLossAndRelease(t *testing.T) {
	r := New(domain.Config{MaxOrder: 1000, MaxExposure: 1000, MaxLoss: 100})
	if err := r.Reserve("a", 1000, 1, 1001, 0, 0); err != nil {
		t.Fatal(err)
	}
	if err := r.Reserve("a", 1000, 1, 1001, 0, 0); err != nil {
		t.Fatal(err)
	}
	if r.Reserve("a", 999, 1, 1001, 0, 0) == nil {
		t.Fatal("conflict accepted")
	}
	r.Release("a")
	if r.Reserve("b", 1000, 1, 1001, 0, -100) == nil {
		t.Fatal("loss boundary accepted")
	}
	if r.Reserve("b", 1000, 1, 1000, 0, 0) == nil {
		t.Fatal("fee overspent cash")
	}
}
func TestStopLinearizesWithSubmission(t *testing.T) {
	g := NewGate()
	if g.Submit(func() error { return nil }) == nil {
		t.Fatal("restart not stopped")
	}
	g.Set(false)
	entered, release, stopped := make(chan struct{}), make(chan struct{}), make(chan struct{})
	go func() { _ = g.Submit(func() error { close(entered); <-release; return nil }) }()
	<-entered
	go func() { g.Set(true); close(stopped) }()
	close(release)
	<-stopped
	for i := 0; i < 100; i++ {
		if g.Submit(func() error { t.Error("accepted after stop acknowledgement"); return nil }) == nil {
			t.Fatal("stop bypass")
		}
	}
}
