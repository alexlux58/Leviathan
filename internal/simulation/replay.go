package simulation

import (
	"context"
	"errors"
	"fmt"

	"leviathan/internal/domain"
	"leviathan/internal/execution"
	"leviathan/internal/risk"
	"leviathan/internal/strategy"
)

func Run(ctx context.Context, c domain.Config, events []domain.Event, datasetSHA string, gate *risk.Gate) (domain.Result, error) {
	if err := c.Validate(); err != nil {
		return domain.Result{}, err
	}
	if len(events) < c.Window+1 || len(events) > 10_000 || gate == nil {
		return domain.Result{}, errors.New("invalid replay stream or stop gate")
	}
	// Validate even direct callers, independently of the CSV adapter.
	for i, e := range events {
		if e.Symbol != c.Symbol || e.Price < 1 || e.Price > 100_000_000 || e.Sequence != int64(i+1) || e.Timestamp.IsZero() || (i > 0 && !e.Timestamp.After(events[i-1].Timestamp)) {
			return domain.Result{}, errors.New("invalid replay event sequence")
		}
	}
	out := domain.Result{Schema: "aegis.result.v1", Engine: domain.EngineVersion, StrategyVersion: domain.StrategyVersion, FillModel: domain.FillModel, Dataset: "synthetic-v1", DatasetSHA: datasetSHA, ConfigSHA: domain.Hash(c), Config: c, Curve: []domain.Point{}, Orders: []domain.Order{}}
	b := execution.NewBook()
	r := risk.New(c)
	s := strategy.New(c)
	cash, qty, fees, slippage, peak, maxDD := c.InitialCash, int64(0), int64(0), int64(0), c.InitialCash, int64(0)
	pending := -1
	var pendingOrder domain.Order
	for _, e := range events {
		if err := ctx.Err(); err != nil {
			return domain.Result{}, err
		}
		if pending >= 0 {
			o := pendingOrder
			adjust := domain.CostBPS(e.Price, c.Slippage)
			price := e.Price + adjust
			if o.Side == "SELL" {
				price = e.Price - adjust
			}
			n := price * o.Quantity
			fee := domain.CostBPS(n, c.Fee)
			reason := ""
			if o.Side == "BUY" {
				switch {
				case cash-n-fee < 0:
					reason = "fill rejected: insufficient cash after price gap"
				case n > c.MaxOrder:
					reason = "fill rejected: order limit after price gap"
				case (qty+o.Quantity)*e.Price > c.MaxExposure:
					reason = "fill rejected: exposure after price gap"
				case cash+qty*e.Price-c.InitialCash <= -c.MaxLoss:
					reason = "fill rejected: loss limit"
				}
				if reason == "" {
					cash -= n + fee
					qty += o.Quantity
				}
			} else if qty < o.Quantity {
				reason = "fill rejected: insufficient inventory"
			} else {
				cash += n - fee
				qty -= o.Quantity
			}
			if reason != "" {
				_ = b.Finish(pending, "REJECTED", reason, 0, 0, 0)
			} else {
				_ = b.Finish(pending, "FILLED", "", e.Sequence, price, fee)
				fees += fee
				slippage += adjust * o.Quantity
			}
			r.Release(o.ID)
			pending = -1
		}
		equity := cash + qty*e.Price
		if equity > peak {
			peak = equity
		}
		if dd := peak - equity; dd > maxDD {
			maxDD = dd
		}
		out.Curve = append(out.Curve, domain.Point{Timestamp: e.Timestamp, Sequence: e.Sequence, Price: e.Price, Equity: equity, Cash: cash, Quantity: qty})
		target := s.Target(e, qty > 0)
		if target == (qty > 0) {
			continue
		}
		side := "BUY"
		quantity := c.Quantity
		if !target {
			side = "SELL"
			quantity = qty
		}
		o := domain.Order{ID: fmt.Sprintf("%s-%06d", out.ConfigSHA[:12], e.Sequence), Side: side, Quantity: quantity, SignalSequence: e.Sequence, Status: "PENDING"}
		idx, err := b.Accept(o)
		if err != nil {
			return domain.Result{}, err
		}
		err = gate.Submit(func() error {
			if side == "SELL" {
				return nil
			} // Reducing orders do not reserve new exposure.
			n := (e.Price + domain.CostBPS(e.Price, c.Slippage)) * quantity
			return r.Reserve(o.ID, n, domain.CostBPS(n, c.Fee), cash, qty*e.Price, equity-c.InitialCash)
		})
		if err != nil {
			_ = b.Finish(idx, "REJECTED", err.Error(), 0, 0, 0)
			continue
		}
		pending = idx
		pendingOrder = o
	}
	if pending >= 0 {
		_ = b.Finish(pending, "EXPIRED", "end of dataset; no next event", 0, 0, 0)
		r.Release(pendingOrder.ID)
	}
	out.Orders = b.All()
	last := events[len(events)-1]
	out.Metrics = domain.Metrics{InitialCash: c.InitialCash, Equity: cash + qty*last.Price, NetPnL: cash + qty*last.Price - c.InitialCash, GrossPnL: cash + qty*last.Price - c.InitialCash + fees + slippage, Fees: fees, Slippage: slippage, MaxDrawdown: maxDD, Position: qty, Exposure: qty * last.Price}
	for _, o := range out.Orders {
		switch o.Status {
		case "FILLED":
			out.Metrics.Filled++
		case "REJECTED":
			out.Metrics.Rejected++
		case "EXPIRED":
			out.Metrics.Expired++
		}
	}
	out.Hash = domain.Hash(out)
	return out, nil
}
