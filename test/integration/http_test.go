package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"leviathan/internal/domain"
	"leviathan/internal/experiments"
)

// This opt-in test exercises a real local HTTP server. It requires stop engaged
// and never resumes the simulator, submits broker orders, or creates new jobs.
func TestLocalAPI(t *testing.T) {
	base := os.Getenv("LEVIATHAN_API_URL")
	if base == "" {
		t.Skip("set LEVIATHAN_API_URL to run the real-server smoke test")
	}
	if base != "http://127.0.0.1:8787" {
		t.Fatal("smoke test is restricted to the loopback research service")
	}
	token := os.Getenv("LEVIATHAN_OPERATOR_TOKEN")
	if len(token) < 24 {
		t.Fatal("operator token missing")
	}
	client := &http.Client{Timeout: 5 * time.Second}
	request := func(method, path string, body any, key string, auth bool, want int) []byte {
		t.Helper()
		var data []byte
		if body != nil {
			var err error
			data, err = json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
		}
		req, err := http.NewRequest(method, base+path, bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if auth {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		response, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		raw, err := io.ReadAll(io.LimitReader(response.Body, 50<<20))
		if err != nil {
			t.Fatal(err)
		}
		if response.StatusCode != want {
			t.Fatalf("%s %s: wanted %d, got %d", method, path, want, response.StatusCode)
		}
		return raw
	}
	request("GET", "/v1/health", nil, "", false, 200)
	request("GET", "/v1/ready", nil, "", false, 200)
	request("GET", "/v1/status", nil, "", false, 401)
	var status struct {
		Stopped        bool `json:"stopped"`
		StorageHealthy bool `json:"storage_healthy"`
	}
	if err := json.Unmarshal(request("GET", "/v1/status", nil, "", true, 200), &status); err != nil {
		t.Fatal(err)
	}
	if !status.Stopped || !status.StorageHealthy {
		t.Fatal("expected healthy storage and emergency stop engaged")
	}
	request("POST", "/v1/trading/activation-requests", map[string]string{}, "", true, 403)
	var records []experiments.Record
	if err := json.Unmarshal(request("GET", "/v1/experiments", nil, "", true, 200), &records); err != nil {
		t.Fatal(err)
	}
	c := domain.Config{Name: "smoke", Strategy: "momentum", Symbol: "AAPL", Mode: "HISTORICAL_REPLAY", InitialCash: 10000000, Quantity: 10, Window: 12, Threshold: 30, Fee: 5, Slippage: 3, MaxOrder: 250000, MaxExposure: 1000000, MaxLoss: 250000}
	request("POST", "/v1/experiments", c, "stopped-smoke-job", true, 409)
	c.Mode = "LIVE_TRADING"
	request("POST", "/v1/experiments", c, "disabled-live-smoke", true, 400)
	if len(records) > 0 {
		first := records[0]
		var retry experiments.Record
		if err := json.Unmarshal(request("POST", "/v1/experiments", first.Result.Config, first.Key, true, 200), &retry); err != nil {
			t.Fatal(err)
		}
		if retry.ID != first.ID || retry.Result.Hash != first.Result.Hash {
			t.Fatal("HTTP retry changed persisted result")
		}
		request("GET", "/v1/experiments/"+first.ID, nil, "", true, 200)
	}
	var after []experiments.Record
	if err := json.Unmarshal(request("GET", "/v1/experiments", nil, "", true, 200), &after); err != nil {
		t.Fatal(err)
	}
	if len(after) != len(records) {
		t.Fatal("smoke test unexpectedly created a job")
	}
	t.Log("Health, auth denial, live rejection, stop enforcement, persisted records and idempotent HTTP retry verified")
}
