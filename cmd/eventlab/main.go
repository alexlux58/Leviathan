// Command eventlab demonstrates delivery failures around the real local replay
// store. Only the synthetic fixture and a new temporary directory are reachable.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"leviathan/internal/domain"
	"leviathan/internal/experiments"
	"leviathan/internal/risk"
)

const fixtureSHA = "3955dfe77b2e618630cd6ed4c747cb5624f1d59319e90d7e4b274c178d9c4409"
const maxReceives = 3

type job struct {
	key    string
	config domain.Config
}

// Private lesson output, one JSON object per line. Only a new commit carries
// a full result. Repeated deliveries reference that original record by ID.
type event struct {
	Kind    string              `json:"event"`
	Key     string              `json:"key,omitempty"`
	Attempt int                 `json:"attempt,omitempty"`
	ID      string              `json:"id,omitempty"`
	Reason  string              `json:"reason,omitempty"`
	Record  *experiments.Record `json:"record,omitempty"`
	Count   int                 `json:"count,omitempty"`
}

func baseline() domain.Config {
	return domain.Config{
		Name: "Momentum · baseline", Strategy: "momentum", Symbol: "AAPL",
		Mode: "HISTORICAL_REPLAY", InitialCash: 10_000_000, Quantity: 10,
		Window: 12, Threshold: 30, Fee: 5, Slippage: 3,
		MaxOrder: 250_000, MaxExposure: 1_000_000, MaxLoss: 250_000,
	}
}

// One pending experiment fits in the channel. The sender waits if the worker
// falls behind. No market price or order crosses this channel.
func produce(ctx context.Context, base domain.Config) <-chan job {
	queue := make(chan job, 1)
	go func() {
		defer close(queue)
		for _, strategy := range []string{"unknown", "mean_reversion", "moving_average", "momentum"} {
			c := base
			c.Strategy = strategy
			if strategy != "momentum" {
				c.Name = strategy + " · baseline"
			}
			select {
			case queue <- job{"lab-" + strategy, c}:
			case <-ctx.Done():
				return
			}
		}
	}()
	return queue
}

func run(ctx context.Context, fixture []byte, base domain.Config, out io.Writer) (err error) {
	if fmt.Sprintf("%x", sha256.Sum256(fixture)) != fixtureSHA {
		return errors.New("expected the unmodified synthetic-v1.csv fixture")
	}
	if err := base.Validate(); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "leviathan-eventlab-")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()
	open := func() (*experiments.Store, error) {
		return experiments.Open(dir, fixture, "unavailable-offline-lab")
	}
	store, err := open()
	if err != nil {
		return err
	}
	defer func() {
		if store != nil {
			err = errors.Join(err, store.Close())
		}
	}()
	if err := store.Control(false, "isolated synthetic delivery exercise"); err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	enc := json.NewEncoder(out)
	var dead []job
	for j := range produce(ctx, base) {
		for attempt := 1; attempt <= maxReceives; attempt++ {
			if err := ctx.Err(); err != nil {
				return err
			}
			rec, reused, err := store.Run(ctx, j.key, j.config)
			if err != nil {
				// Only the deliberately invalid message exercises the retry
				// budget. Storage, stop, and other failures abort the lesson.
				if j.config.Strategy != "unknown" || j.config.Validate() == nil {
					return err
				}
				action := "retry"
				if attempt == maxReceives {
					action = "dead_letter"
					dead = append(dead, j)
				}
				if err := enc.Encode(event{Kind: action, Key: j.key, Attempt: attempt, Reason: err.Error()}); err != nil {
					return err
				}
				continue
			}
			if reused || j.config.Strategy == "unknown" {
				return errors.New("unexpected first delivery outcome")
			}
			if err := enc.Encode(event{Kind: "committed", Key: j.key, Attempt: attempt, ID: rec.ID, Record: &rec}); err != nil {
				return err
			}
			if j.config.Strategy == "momentum" {
				// Drop the last acknowledgment. The harness retains the job
				// in memory while the actual single-writer store is reopened.
				if err := enc.Encode(event{Kind: "ack_lost", Key: j.key, ID: rec.ID}); err != nil {
					return err
				}
				closeErr := store.Close()
				store = nil
				if closeErr != nil {
					return closeErr
				}
				store, err = open()
				if err != nil {
					return err
				}
				if err := recoverDelivery(ctx, store, j, rec, enc); err != nil {
					return err
				}
			}
			if err := enc.Encode(event{Kind: "ack", Key: j.key, ID: rec.ID}); err != nil {
				return err
			}
			break
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(dead) != 1 || len(store.Records()) != 3 {
		return errors.New("expected three saved experiments and one dead letter")
	}
	return enc.Encode(event{Kind: "finished", Count: len(store.Records())})
}

func recoverDelivery(ctx context.Context, s *experiments.Store, j job, first experiments.Record, enc *json.Encoder) error {
	if !s.Gate.Stopped() {
		return errors.New("restart failed to engage stop")
	}
	if err := enc.Encode(event{Kind: "reopened_stopped"}); err != nil {
		return err
	}
	rec, reused, err := s.Run(ctx, j.key, j.config)
	if err != nil {
		return err
	}
	if !reused || rec.ID != first.ID || rec.Result.Hash != first.Result.Hash {
		return errors.New("retry did not return the original record")
	}
	if err := enc.Encode(event{Kind: "reused", Key: j.key, Attempt: 2, ID: rec.ID}); err != nil {
		return err
	}
	changed := j.config
	changed.Window++
	if _, _, err := s.Run(ctx, j.key, changed); !errors.Is(err, experiments.ErrConflict) {
		return errors.New("expected a conflict for a changed lookback")
	}
	if err := enc.Encode(event{Kind: "conflict", Key: j.key, Reason: experiments.ErrConflict.Error()}); err != nil {
		return err
	}
	if _, _, err := s.Run(ctx, "lab-fresh", j.config); !errors.Is(err, risk.ErrStopped) {
		return errors.New("expected a new job to be blocked after restart")
	}
	return enc.Encode(event{Kind: "blocked", Key: "lab-fresh", Reason: risk.ErrStopped.Error()})
}

func main() {
	c := baseline()
	simulate := flag.Bool("simulate", false, "authorize this isolated synthetic exercise only")
	flag.Int64Var(&c.MaxOrder, "max-order-cents", c.MaxOrder, "buy limit in whole US cents")
	flag.Int64Var(&c.Slippage, "slippage-bps", c.Slippage, "simulated slippage in whole basis points")
	flag.Parse()
	if !*simulate || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	fixture, err := os.ReadFile("testdata/synthetic-v1.csv")
	if err == nil {
		err = run(context.Background(), fixture, c, os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "eventlab:", err)
		os.Exit(1)
	}
}
