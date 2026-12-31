package management

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"leviathan/internal/domain"
	"leviathan/internal/experiments"
	"leviathan/internal/risk"
)

type API struct {
	Store          *experiments.Store
	Token          string
	AllowedHosts   map[string]bool
	AllowedOrigins map[string]bool
	Web            http.Handler
	requests       atomic.Uint64
	denied         atomic.Uint64
	busy           chan struct{}
}

func New(s *experiments.Store, token string) *API {
	return &API{Store: s, Token: token, AllowedHosts: map[string]bool{"127.0.0.1:8787": true, "localhost:8787": true}, AllowedOrigins: map[string]bool{"http://127.0.0.1:8787": true, "http://localhost:8787": true, "http://127.0.0.1:5173": true, "http://localhost:5173": true}, busy: make(chan struct{}, 1)}
}
func write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func failure(w http.ResponseWriter, status int, msg string) {
	write(w, status, map[string]string{"error": msg})
}
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	if r.Header.Get("Content-Type") != "application/json" {
		return errors.New("Content-Type must be application/json")
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return errors.New("invalid JSON or unknown fields")
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return errors.New("expected one JSON object")
	}
	return nil
}

var keyPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{8,128}$`)
var idPattern = regexp.MustCompile(`^[a-f0-9]{24}$`)

func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.requests.Add(1)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
	if !a.AllowedHosts[r.Host] {
		failure(w, 403, "unexpected Host")
		return
	}
	if origin := r.Header.Get("Origin"); origin != "" && !a.AllowedOrigins[origin] {
		failure(w, 403, "unexpected browser Origin")
		return
	}
	if r.URL.Path == "/v1/health" && r.Method == http.MethodGet {
		write(w, 200, map[string]string{"status": "ok", "engine": domain.EngineVersion})
		return
	}
	if r.URL.Path == "/v1/ready" && r.Method == http.MethodGet {
		if !a.Store.Healthy() {
			failure(w, 503, "storage unavailable")
			return
		}
		write(w, 200, map[string]string{"status": "ready"})
		return
	}
	if !strings.HasPrefix(r.URL.Path, "/v1/") {
		if a.Web != nil {
			a.Web.ServeHTTP(w, r)
			return
		}
		http.NotFound(w, r)
		return
	}
	// Empty server credentials can never authenticate a request.
	auth := r.Header.Get("Authorization")
	expected := "Bearer " + a.Token
	if len(a.Token) < 24 || subtle.ConstantTimeCompare([]byte(auth), []byte(expected)) != 1 {
		a.denied.Add(1)
		failure(w, 401, "operator token required")
		return
	}
	switch {
	case r.URL.Path == "/v1/status" && r.Method == "GET":
		write(w, 200, map[string]any{"mode": "HISTORICAL_REPLAY", "source": "synthetic-v1", "balance_type": "SIMULATED", "account": "local-research", "stopped": a.Store.Gate.Stopped(), "storage_healthy": a.Store.Healthy(), "engine": domain.EngineVersion, "requests": a.requests.Load(), "denied": a.denied.Load(), "integrations": map[string]string{"alpaca": "not_connected", "nautilus": "not_integrated", "aws": "not_deployed", "futures": "not_validated"}})
	case r.URL.Path == "/v1/markets" && r.Method == "GET":
		write(w, 200, []map[string]any{{"symbol": "AAPL", "market": "US equities", "source": "synthetic-v1", "coverage": "replay only", "tradable": true}, {"symbol": "BTC/USD", "market": "Cryptocurrency", "source": "synthetic-v1", "coverage": "whole-lot replay only", "tradable": true}, {"symbol": "ES", "market": "Futures", "source": "none", "coverage": "adapter not validated", "tradable": false}})
	case r.URL.Path == "/v1/strategies" && r.Method == "GET":
		write(w, 200, []map[string]string{{"id": "momentum", "name": "Price momentum", "version": domain.StrategyVersion}, {"id": "mean_reversion", "name": "Mean reversion", "version": domain.StrategyVersion}, {"id": "moving_average", "name": "Moving average", "version": domain.StrategyVersion}})
	case r.URL.Path == "/v1/experiments" && r.Method == "GET":
		write(w, 200, a.Store.Records())
	case r.URL.Path == "/v1/experiments" && r.Method == "POST":
		key := r.Header.Get("Idempotency-Key")
		if !keyPattern.MatchString(key) {
			failure(w, 400, "valid Idempotency-Key required")
			return
		}
		var c domain.Config
		if err := decode(w, r, &c); err != nil {
			failure(w, 400, err.Error())
			return
		}
		if err := c.Validate(); err != nil {
			failure(w, 400, err.Error())
			return
		}
		select {
		case a.busy <- struct{}{}:
			defer func() { <-a.busy }()
		default:
			failure(w, 429, "another local replay is running; retry with the same idempotency key")
			return
		}
		rec, reused, err := a.Store.Run(r.Context(), key, c)
		if err != nil {
			switch {
			case errors.Is(err, experiments.ErrConflict), errors.Is(err, risk.ErrStopped):
				failure(w, 409, err.Error())
			case errors.Is(err, experiments.ErrQuota):
				failure(w, 429, err.Error())
			default:
				failure(w, 503, "experiment could not complete; inspect local service logs and storage")
			}
			return
		}
		status := 201
		if reused {
			status = 200
		}
		write(w, status, rec)
	case strings.HasPrefix(r.URL.Path, "/v1/experiments/") && r.Method == "GET":
		id := strings.TrimPrefix(r.URL.Path, "/v1/experiments/")
		if !idPattern.MatchString(id) {
			failure(w, 404, "experiment not found")
			return
		}
		for _, rec := range a.Store.Records() {
			if rec.ID == id {
				write(w, 200, rec)
				return
			}
		}
		failure(w, 404, "experiment not found")
	case r.URL.Path == "/v1/audit" && r.Method == "GET":
		write(w, 200, a.Store.Audits())
	case (r.URL.Path == "/v1/operations/emergency-stop" || r.URL.Path == "/v1/operations/reset") && r.Method == "POST":
		var v struct {
			Reason       string `json:"reason"`
			Confirmation string `json:"confirmation"`
		}
		if err := decode(w, r, &v); err != nil {
			failure(w, 400, err.Error())
			return
		}
		v.Reason = strings.TrimSpace(v.Reason)
		if len(v.Reason) < 5 || len(v.Reason) > 240 {
			failure(w, 400, "reason must contain 5–240 bytes")
			return
		}
		stop := r.URL.Path == "/v1/operations/emergency-stop"
		if !stop && v.Confirmation != "RESUME SIMULATION" {
			failure(w, 400, "exact RESUME SIMULATION confirmation required")
			return
		}
		if err := a.Store.Control(stop, v.Reason); err != nil {
			failure(w, 503, "control audit could not persist; simulation remains stopped")
			return
		}
		write(w, 200, map[string]bool{"stopped": a.Store.Gate.Stopped()})
	case r.URL.Path == "/v1/trading/activation-requests" && r.Method == "POST":
		failure(w, 403, "LIVE_TRADING is disabled; M10 requires independent review and explicit approval")
	default:
		failure(w, 404, "route or method not found")
	}
}

func Server(handler http.Handler) *http.Server {
	return &http.Server{Addr: "127.0.0.1:8787", Handler: handler, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 5 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
}
