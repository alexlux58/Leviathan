package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"
)

const EngineVersion = "aegis-replay/0.1.0"
const StrategyVersion = "baselines/1.0.0"
const FillModel = "next-event-whole-lot/1.0.0"

type Event struct {
	Sequence  int64     `json:"sequence"`
	Timestamp time.Time `json:"timestamp"`
	Symbol    string    `json:"symbol"`
	Price     int64     `json:"price_cents"`
}

type Config struct {
	Name        string `json:"name"`
	Strategy    string `json:"strategy"`
	Symbol      string `json:"symbol"`
	Mode        string `json:"mode"`
	InitialCash int64  `json:"initial_cash_cents"`
	Quantity    int64  `json:"quantity"`
	Window      int    `json:"window"`
	Threshold   int64  `json:"threshold_bps"`
	Fee         int64  `json:"fee_bps"`
	Slippage    int64  `json:"slippage_bps"`
	MaxOrder    int64  `json:"max_order_cents"`
	MaxExposure int64  `json:"max_exposure_cents"`
	MaxLoss     int64  `json:"max_loss_cents"`
}

func (c Config) Validate() error {
	if c.Mode != "HISTORICAL_REPLAY" {
		return errors.New("only HISTORICAL_REPLAY is implemented; broker and live execution are disabled")
	}
	if c.Symbol != "AAPL" && c.Symbol != "BTC/USD" {
		return errors.New("unsupported replay instrument; futures require a validated adapter")
	}
	if c.Strategy != "momentum" && c.Strategy != "mean_reversion" && c.Strategy != "moving_average" {
		return errors.New("unknown strategy")
	}
	if len(c.Name) < 1 || len(c.Name) > 80 {
		return errors.New("name must contain 1–80 bytes")
	}
	if c.InitialCash < 10000 || c.InitialCash > 1_000_000_000_000 || c.Quantity < 1 || c.Quantity > 1000 || c.Window < 2 || c.Window > 100 || c.Threshold < 1 || c.Threshold > 2000 || c.Fee < 0 || c.Fee > 100 || c.Slippage < 0 || c.Slippage > 1000 {
		return errors.New("invalid capital, quantity, window, threshold, fee or slippage bounds")
	}
	if c.MaxOrder < 1 || c.MaxOrder > c.InitialCash || c.MaxExposure < 1 || c.MaxExposure > c.InitialCash || c.MaxLoss < 1 || c.MaxLoss > c.InitialCash {
		return errors.New("risk limits must be positive and no greater than starting cash")
	}
	return nil
}

type Order struct {
	ID             string `json:"id"`
	Side           string `json:"side"`
	Quantity       int64  `json:"quantity"`
	SignalSequence int64  `json:"signal_sequence"`
	FillSequence   int64  `json:"fill_sequence,omitempty"`
	Price          int64  `json:"price_cents,omitempty"`
	Fee            int64  `json:"fee_cents"`
	Status         string `json:"status"`
	Reason         string `json:"reason,omitempty"`
}

type Point struct {
	Timestamp time.Time `json:"timestamp"`
	Sequence  int64     `json:"sequence"`
	Price     int64     `json:"price_cents"`
	Equity    int64     `json:"equity_cents"`
	Cash      int64     `json:"cash_cents"`
	Quantity  int64     `json:"quantity"`
}

type Metrics struct {
	InitialCash int64 `json:"initial_cash_cents"`
	Equity      int64 `json:"equity_cents"`
	NetPnL      int64 `json:"net_pnl_cents"`
	GrossPnL    int64 `json:"gross_pnl_cents"`
	Fees        int64 `json:"fees_cents"`
	Slippage    int64 `json:"slippage_cents"`
	MaxDrawdown int64 `json:"max_drawdown_cents"`
	Filled      int   `json:"filled_orders"`
	Rejected    int   `json:"rejected_orders"`
	Expired     int   `json:"expired_orders"`
	Position    int64 `json:"position_quantity"`
	Exposure    int64 `json:"exposure_cents"`
}

type Result struct {
	Schema          string  `json:"schema"`
	Engine          string  `json:"engine"`
	StrategyVersion string  `json:"strategy_version"`
	FillModel       string  `json:"fill_model"`
	Dataset         string  `json:"dataset"`
	DatasetSHA      string  `json:"dataset_sha256"`
	ConfigSHA       string  `json:"config_sha256"`
	Config          Config  `json:"config"`
	Metrics         Metrics `json:"metrics"`
	Curve           []Point `json:"curve"`
	Orders          []Order `json:"orders"`
	Hash            string  `json:"result_sha256"`
}

func Hash(v any) string {
	b, _ := json.Marshal(v)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func CostBPS(n, bps int64) int64 { return (n*bps + 9999) / 10000 }
