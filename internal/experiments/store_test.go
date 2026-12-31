package experiments

import (
	"context"
	"errors"
	"leviathan/internal/domain"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func fixture(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("../../testdata/synthetic-v1.csv")
	if err != nil {
		t.Fatal(err)
	}
	return data
}
func cfg() domain.Config {
	return domain.Config{Name: "store-test", Strategy: "momentum", Symbol: "AAPL", Mode: "HISTORICAL_REPLAY", InitialCash: 10000000, Quantity: 10, Window: 12, Threshold: 30, Fee: 5, Slippage: 3, MaxOrder: 250000, MaxExposure: 1000000, MaxLoss: 250000}
}
func TestDurableIdempotencyAndExclusiveWriter(t *testing.T) {
	dir := t.TempDir()
	data := fixture(t)
	s, err := Open(dir, data, "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Open(dir, data, "test"); err == nil {
		t.Fatal("second writer acquired directory")
	}
	if err = s.Control(false, "unit test resume"); err != nil {
		t.Fatal(err)
	}
	a, _, err := s.Run(context.Background(), "same-key-123", cfg())
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	s, err = Open(dir, data, "test")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if !s.Gate.Stopped() {
		t.Fatal("restart auto-resumed")
	}
	b, reused, err := s.Run(context.Background(), "same-key-123", cfg())
	if err != nil || !reused || a.ID != b.ID {
		t.Fatal("idempotency lost after restart", err)
	}
	c := cfg()
	c.Window++
	if _, _, err = s.Run(context.Background(), "same-key-123", c); !errors.Is(err, ErrConflict) {
		t.Fatal("conflicting config accepted")
	}
}
func TestConcurrentDuplicateJobCommitsOnce(t *testing.T) {
	s, err := Open(t.TempDir(), fixture(t), "test")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_ = s.Control(false, "test concurrency")
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := s.Run(context.Background(), "same-key-123", cfg()); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if len(s.Records()) != 1 {
		t.Fatal("duplicate business state")
	}
}
func TestCorruptionAndWriteFailureFailClosed(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir, fixture(t), "test")
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	if err = os.WriteFile(filepath.Join(dir, "state.json"), []byte("{corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Open(dir, fixture(t), "test"); err == nil {
		t.Fatal("corrupt storage accepted")
	}
	parent := t.TempDir()
	path := filepath.Join(parent, "data")
	s, err = Open(path, fixture(t), "test")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	_ = s.Control(false, "test write failure")
	if err = os.Rename(path, path+"-backup"); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte("blocked"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err = s.Run(context.Background(), "fail-key-123", cfg()); err == nil || !s.Gate.Stopped() || s.Healthy() {
		t.Fatal("write failure did not fail closed")
	}
}
