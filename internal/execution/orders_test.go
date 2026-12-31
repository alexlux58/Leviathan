package execution

import (
	"leviathan/internal/domain"
	"testing"
)

func TestOrderIdempotencyAndTerminalTransitions(t *testing.T) {
	b := NewBook()
	o := domain.Order{ID: "stable", Side: "BUY", Quantity: 1, SignalSequence: 2, Status: "PENDING"}
	idx, err := b.Accept(o)
	if err != nil {
		t.Fatal(err)
	}
	idx2, err := b.Accept(o)
	if err != nil || idx2 != idx || len(b.All()) != 1 {
		t.Fatal("duplicate order")
	}
	o.Quantity = 2
	if _, err = b.Accept(o); err == nil {
		t.Fatal("conflict accepted")
	}
	if b.Finish(idx, "FILLED", "", 2, 100, 0) == nil {
		t.Fatal("same-event fill accepted")
	}
	if err = b.Finish(idx, "FILLED", "", 3, 100, 0); err != nil {
		t.Fatal(err)
	}
	if b.Finish(idx, "REJECTED", "", 0, 0, 0) == nil {
		t.Fatal("terminal state changed")
	}
}
