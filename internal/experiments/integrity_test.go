package experiments

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestStoredResultHashDetectsTampering(t *testing.T) {
	dir := t.TempDir()
	data := fixture(t)
	s, err := Open(dir, data, "test")
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Control(false, "prepare integrity test")
	if _, _, err = s.Run(context.Background(), "hash-key-123", cfg()); err != nil {
		t.Fatal(err)
	}
	s.Close()
	p := filepath.Join(dir, "state.json")
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var st state
	if err = json.Unmarshal(raw, &st); err != nil {
		t.Fatal(err)
	}
	st.Records[0].Result.Metrics.Equity++
	raw, err = json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(p, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if reopened, err := Open(dir, data, "test"); err == nil {
		reopened.Close()
		t.Fatal("tampered result accepted")
	}
}
