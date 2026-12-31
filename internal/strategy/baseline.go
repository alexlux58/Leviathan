package strategy

import "leviathan/internal/domain"

type Strategy interface{ Target(domain.Event, bool) bool }

type Baseline struct {
	config domain.Config
	prices []int64
}

func New(c domain.Config) *Baseline { return &Baseline{config: c, prices: make([]int64, 0, c.Window)} }

// Target uses only events delivered so far and keeps the position inside a dead band.
func (s *Baseline) Target(e domain.Event, holding bool) bool {
	s.prices = append(s.prices, e.Price)
	if len(s.prices) > s.config.Window {
		s.prices = s.prices[1:]
	}
	if len(s.prices) < s.config.Window {
		return holding
	}
	ref := s.prices[0]
	if s.config.Strategy == "moving_average" || s.config.Strategy == "mean_reversion" {
		var sum int64
		for _, p := range s.prices {
			sum += p
		}
		ref = sum / int64(len(s.prices))
	}
	delta := (e.Price - ref) * 10000
	bound := ref * s.config.Threshold
	if s.config.Strategy == "mean_reversion" {
		if delta < -bound {
			return true
		}
		if delta > bound {
			return false
		}
	} else {
		if delta > bound {
			return true
		}
		if delta < -bound {
			return false
		}
	}
	return holding
}
