package marketdata

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"leviathan/internal/domain"
)

// Parse validates the complete untrusted stream before any event is tradable.
func Parse(data []byte, symbol string) ([]domain.Event, string, error) {
	if len(data) > 2<<20 {
		return nil, "", errors.New("dataset exceeds 2 MiB")
	}
	h := sha256.Sum256(data)
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = 4
	header, err := r.Read()
	if err != nil || fmt.Sprint(header) != "[sequence timestamp symbol price_cents]" {
		return nil, "", errors.New("invalid market CSV header")
	}
	events := make([]domain.Event, 0, 256)
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, "", fmt.Errorf("CSV: %w", err)
		}
		seq, e1 := strconv.ParseInt(row[0], 10, 64)
		ts, e2 := time.Parse(time.RFC3339Nano, row[1])
		price, e3 := strconv.ParseInt(row[3], 10, 64)
		if e1 != nil || e2 != nil || e3 != nil || seq < 1 || price < 1 || price > 100_000_000 || (row[2] != "AAPL" && row[2] != "BTC/USD") {
			return nil, "", errors.New("invalid market event")
		}
		if row[2] != symbol {
			continue
		}
		if len(events) == 0 && seq != 1 {
			return nil, "", errors.New("stream must start at sequence 1")
		}
		if len(events) > 0 {
			prev := events[len(events)-1]
			if seq != prev.Sequence+1 || !ts.After(prev.Timestamp) {
				return nil, "", errors.New("sequence gap, duplicate or nonmonotonic timestamp")
			}
		}
		events = append(events, domain.Event{Sequence: seq, Timestamp: ts, Symbol: row[2], Price: price})
		if len(events) > 10_000 {
			return nil, "", errors.New("event quota exceeded")
		}
	}
	if len(events) < 2 {
		return nil, "", errors.New("insufficient events")
	}
	return events, hex.EncodeToString(h[:]), nil
}
