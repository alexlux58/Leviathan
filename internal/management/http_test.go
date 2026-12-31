package management

import (
	"bytes"
	"encoding/json"
	"leviathan/internal/domain"
	"leviathan/internal/experiments"
	"net/http/httptest"
	"os"
	"testing"
)

const testToken = "test-only-operator-token-32-characters"

func newAPI(t *testing.T) *API {
	t.Helper()
	data, err := os.ReadFile("../../testdata/synthetic-v1.csv")
	if err != nil {
		t.Fatal(err)
	}
	s, err := experiments.Open(t.TempDir(), data, "test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return New(s, testToken)
}
func call(a *API, method, path, body, token, origin, key string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://127.0.0.1:8787"+path, bytes.NewBufferString(body))
	r.Header.Set("Content-Type", "application/json")
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if origin != "" {
		r.Header.Set("Origin", origin)
	}
	r.Header.Set("Idempotency-Key", key)
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}
func TestAuthorizationAndControlContracts(t *testing.T) {
	a := newAPI(t)
	cases := []struct {
		method, path, body, token, origin string
		status                            int
	}{
		{"GET", "/v1/health", "", "", "", 200}, {"GET", "/v1/ready", "", "", "", 200}, {"GET", "/v1/status", "", "", "", 401}, {"GET", "/v1/status", "", testToken, "https://attacker.invalid", 403}, {"POST", "/v1/trading/activation-requests", "{}", testToken, "", 403}, {"POST", "/v1/operations/reset", `{"reason":"test resume","confirmation":"wrong"}`, testToken, "", 400}, {"POST", "/v1/operations/reset", `{"reason":"test resume","confirmation":"RESUME SIMULATION"}`, testToken, "", 200}, {"GET", "/v1/status", "", testToken, "", 200}, {"POST", "/v1/operations/emergency-stop", `{"reason":"test stop"}`, testToken, "", 200}, {"POST", "/v1/operations/reset", `{"reason":"test resume","confirmation":"RESUME SIMULATION","unexpected":true}`, testToken, "", 400},
	}
	for _, c := range cases {
		w := call(a, c.method, c.path, c.body, c.token, c.origin, "")
		if w.Code != c.status {
			t.Fatalf("%s %s: %d %s", c.method, c.path, w.Code, w.Body.String())
		}
	}
	if !a.Store.Gate.Stopped() {
		t.Fatal("stop not enforced")
	}
	r := httptest.NewRequest("GET", "http://evil.invalid/v1/health", nil)
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Fatal("DNS rebinding host accepted")
	}
}
func TestExperimentRESTLifecycle(t *testing.T) {
	a := newAPI(t)
	c := domain.Config{Name: "contract", Strategy: "momentum", Symbol: "AAPL", Mode: "HISTORICAL_REPLAY", InitialCash: 10000000, Quantity: 10, Window: 12, Threshold: 30, Fee: 5, Slippage: 3, MaxOrder: 250000, MaxExposure: 1000000, MaxLoss: 250000}
	b, _ := json.Marshal(c)
	if w := call(a, "POST", "/v1/experiments", string(b), testToken, "", "same-key-123"); w.Code != 409 {
		t.Fatal("stopped job accepted", w.Code)
	}
	_ = a.Store.Control(false, "contract test")
	w := call(a, "POST", "/v1/experiments", string(b), testToken, "", "same-key-123")
	if w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	var rec experiments.Record
	if err := json.Unmarshal(w.Body.Bytes(), &rec); err != nil {
		t.Fatal(err)
	}
	if w = call(a, "POST", "/v1/experiments", string(b), testToken, "", "same-key-123"); w.Code != 200 {
		t.Fatal("retry not reused")
	}
	if w = call(a, "GET", "/v1/experiments/"+rec.ID, "", testToken, "", ""); w.Code != 200 {
		t.Fatal("saved result unavailable")
	}
	c.Window++
	b, _ = json.Marshal(c)
	if w = call(a, "POST", "/v1/experiments", string(b), testToken, "", "same-key-123"); w.Code != 409 {
		t.Fatal("key conflict not rejected")
	}
	c.Mode = "LIVE_TRADING"
	b, _ = json.Marshal(c)
	if w = call(a, "POST", "/v1/experiments", string(b), testToken, "", "live-key-123"); w.Code != 400 {
		t.Fatal("live experiment accepted")
	}
}
