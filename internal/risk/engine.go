package risk

import (
	"errors"
	"sync"

	"leviathan/internal/domain"
)

var ErrStopped = errors.New("emergency stop is engaged")

// Gate serializes stop acknowledgement with acceptance, not with broker cancellation.
type Gate struct {
	mu      sync.Mutex
	stopped bool
}

func NewGate() *Gate             { return &Gate{stopped: true} }
func (g *Gate) Stopped() bool    { g.mu.Lock(); defer g.mu.Unlock(); return g.stopped }
func (g *Gate) Set(stopped bool) { g.mu.Lock(); defer g.mu.Unlock(); g.stopped = stopped }
func (g *Gate) Submit(f func() error) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.stopped {
		return ErrStopped
	}
	return f()
}

type reservation struct{ notional, fee int64 }
type Engine struct {
	mu     sync.Mutex
	config domain.Config
	held   map[string]reservation
}

func New(c domain.Config) *Engine { return &Engine{config: c, held: map[string]reservation{}} }
func (r *Engine) Reserve(id string, notional, fee, cash, exposure, pnl int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if old, ok := r.held[id]; ok {
		if old.notional == notional && old.fee == fee {
			return nil
		}
		return errors.New("conflicting reservation ID")
	}
	if notional < 1 || fee < 0 || notional > r.config.MaxOrder {
		return errors.New("maximum order notional exceeded")
	}
	if pnl <= -r.config.MaxLoss {
		return errors.New("replay loss limit reached")
	}
	var pending, pendingFees int64
	for _, v := range r.held {
		pending += v.notional
		pendingFees += v.fee
	}
	if exposure+pending+notional > r.config.MaxExposure {
		return errors.New("maximum exposure exceeded")
	}
	if pending+pendingFees+notional+fee > cash {
		return errors.New("insufficient available cash")
	}
	r.held[id] = reservation{notional, fee}
	return nil
}
func (r *Engine) Release(id string) { r.mu.Lock(); defer r.mu.Unlock(); delete(r.held, id) }
