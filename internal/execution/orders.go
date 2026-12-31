package execution

import (
	"errors"
	"leviathan/internal/domain"
)

// Book is single-owner; the deterministic replay goroutine owns every transition.
type Book struct {
	orders []domain.Order
	ids    map[string]int
}

func NewBook() *Book { return &Book{orders: []domain.Order{}, ids: map[string]int{}} }
func (b *Book) Accept(o domain.Order) (int, error) {
	if i, ok := b.ids[o.ID]; ok {
		old := b.orders[i]
		if old.Side != o.Side || old.Quantity != o.Quantity || old.SignalSequence != o.SignalSequence {
			return 0, errors.New("conflicting order ID")
		}
		return i, nil
	}
	if o.ID == "" || (o.Side != "BUY" && o.Side != "SELL") || o.Quantity < 1 || o.Status != "PENDING" {
		return 0, errors.New("invalid order command")
	}
	b.orders = append(b.orders, o)
	i := len(b.orders) - 1
	b.ids[o.ID] = i
	return i, nil
}
func (b *Book) Finish(i int, state, reason string, seq, price, fee int64) error {
	if i < 0 || i >= len(b.orders) || b.orders[i].Status != "PENDING" {
		return errors.New("invalid terminal order transition")
	}
	if state != "FILLED" && state != "REJECTED" && state != "EXPIRED" {
		return errors.New("unknown terminal state")
	}
	if state == "FILLED" && (seq <= b.orders[i].SignalSequence || price < 1 || fee < 0) {
		return errors.New("invalid fill")
	}
	o := &b.orders[i]
	o.Status = state
	o.Reason = reason
	if state == "FILLED" {
		o.FillSequence = seq
		o.Price = price
		o.Fee = fee
	}
	return nil
}
func (b *Book) All() []domain.Order { return append([]domain.Order{}, b.orders...) }
