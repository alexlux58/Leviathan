package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"testing"

	"leviathan/internal/domain"
)

func synthetic(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("../../testdata/synthetic-v1.csv")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func events(t *testing.T, c domain.Config) []event {
	t.Helper()
	var stream bytes.Buffer
	if err := run(t.Context(), synthetic(t), c, &stream); err != nil {
		t.Fatal(err)
	}
	var trace []event
	d := json.NewDecoder(&stream)
	for {
		var e event
		err := d.Decode(&e)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		trace = append(trace, e)
	}
	return trace
}

func TestLostAcknowledgment(t *testing.T) {
	trace := events(t, baseline())
	want := []string{"retry", "retry", "dead_letter", "committed", "ack", "committed", "ack", "committed", "ack_lost", "reopened_stopped", "reused", "conflict", "blocked", "ack", "finished"}
	var got []string
	for _, e := range trace {
		got = append(got, e.Kind)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected trace %v", got)
	}
	for i, e := range trace[:3] {
		if e.Attempt != i+1 || e.Reason != "unknown strategy" || e.Key != "lab-unknown" {
			t.Fatal(e)
		}
	}
	first := trace[7].Record
	if first == nil || first.ID == "" || trace[8].ID != first.ID || trace[10].ID != first.ID || trace[13].ID != first.ID || trace[14].Count != 3 {
		t.Fatal("delivery identity or record count changed")
	}
	// This is also the pre-rename console baseline. Do not silently change
	// engine/schema identifiers and invalidate historical comparisons.
	if first.Result.Hash != "79b216f27fa34315e0863d3a8b69356507b918a743d90f80050b24b3853f03dc" {
		t.Fatalf("baseline drift: %s", first.Result.Hash)
	}
}

func TestGapLesson(t *testing.T) {
	c := baseline()
	c.MaxOrder = 184000
	result := events(t, c)[7].Record.Result
	if result.Orders[0].SignalSequence != 12 || result.Orders[0].Reason != "fill rejected: order limit after price gap" ||
		result.Metrics.Rejected != 81 || result.Metrics.Filled != 2 {
		t.Fatal("gap exercise changed")
	}
}

func TestBadInputAndCancellation(t *testing.T) {
	data := synthetic(t)
	c := baseline()
	c.Mode = "LIVE_TRADING"
	if err := run(t.Context(), data, c, io.Discard); err == nil {
		t.Fatal("accepted live mode")
	}
	if err := run(t.Context(), data[1:], baseline(), io.Discard); err == nil {
		t.Fatal("accepted changed fixture")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := run(ctx, data, baseline(), io.Discard); !errors.Is(err, context.Canceled) {
		t.Fatal("ignored cancellation", err)
	}
}
