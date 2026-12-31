package experiments

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"

	"leviathan/internal/domain"
	"leviathan/internal/marketdata"
	"leviathan/internal/risk"
	"leviathan/internal/simulation"
)

var ErrConflict = errors.New("idempotency key was already used with a different configuration")
var ErrQuota = errors.New("local experiment or audit quota reached; archive the data directory before continuing")

type Runtime struct {
	Go          string `json:"go"`
	Platform    string `json:"platform"`
	BinarySHA   string `json:"binary_sha256"`
	ImageDigest string `json:"image_digest"`
}
type Record struct {
	ID       string        `json:"id"`
	Key      string        `json:"idempotency_key"`
	Created  time.Time     `json:"created_at"`
	Duration int64         `json:"duration_us"`
	Status   string        `json:"status"`
	Runtime  Runtime       `json:"runtime"`
	Result   domain.Result `json:"result"`
}
type Audit struct {
	Sequence  int       `json:"sequence"`
	Timestamp time.Time `json:"timestamp"`
	Action    string    `json:"action"`
	Reason    string    `json:"reason"`
	Actor     string    `json:"actor"`
}
type state struct {
	Schema  string   `json:"schema"`
	Records []Record `json:"records"`
	Audit   []Audit  `json:"audit"`
}
type Store struct {
	controlMu   sync.Mutex
	mu          sync.Mutex
	dir         string
	lock        *os.File
	state       state
	fixture     []byte
	Gate        *risk.Gate
	environment Runtime
	failed      error
}

func Open(dir string, fixture []byte, binarySHA string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	lock, err := os.OpenFile(filepath.Join(dir, "process.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		return nil, errors.New("data directory already has a writer")
	}
	s := &Store{dir: dir, lock: lock, Gate: risk.NewGate(), fixture: append([]byte{}, fixture...), environment: Runtime{Go: runtime.Version(), Platform: runtime.GOOS + "/" + runtime.GOARCH, BinarySHA: binarySHA, ImageDigest: "unavailable-local-build"}, state: state{Schema: "aegis.local.v1", Records: []Record{}, Audit: []Audit{}}}
	fail := func(e error) (*Store, error) { s.Close(); return nil, e }
	f, err := os.Open(filepath.Join(dir, "state.json"))
	if err == nil {
		defer f.Close()
		info, e := f.Stat()
		if e != nil {
			return fail(e)
		}
		if info.Size() > 50<<20 {
			return fail(errors.New("state exceeds local storage limit"))
		}
		d := json.NewDecoder(io.LimitReader(f, 50<<20))
		d.DisallowUnknownFields()
		if err = d.Decode(&s.state); err != nil {
			return fail(fmt.Errorf("corrupt state: %w", err))
		}
		var extra any
		if d.Decode(&extra) != io.EOF {
			return fail(errors.New("trailing state data"))
		}
		if s.state.Schema != "aegis.local.v1" || len(s.state.Records) > 100 || len(s.state.Audit) > 5000 {
			return fail(errors.New("invalid state schema or quota"))
		}
		keys := map[string]bool{}
		ids := map[string]bool{}
		for _, rec := range s.state.Records {
			result := rec.Result
			hash := result.Hash
			result.Hash = ""
			if keys[rec.Key] || ids[rec.ID] || rec.Status != "COMPLETED" || result.Config.Validate() != nil || result.ConfigSHA != domain.Hash(result.Config) || hash != domain.Hash(result) {
				return fail(errors.New("state integrity check failed"))
			}
			keys[rec.Key] = true
			ids[rec.ID] = true
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fail(err)
	}
	// Complete fixture validation is required before becoming ready.
	for _, symbol := range []string{"AAPL", "BTC/USD"} {
		if _, _, err := marketdata.Parse(fixture, symbol); err != nil {
			return fail(err)
		}
	}
	s.mu.Lock()
	err = s.commit(s.withAudit(s.state, "startup_stopped", "restart always engages emergency stop"))
	s.mu.Unlock()
	if err != nil {
		return fail(err)
	}
	return s, nil
}

func (s *Store) Close() error {
	if s.lock == nil {
		return nil
	}
	_ = syscall.Flock(int(s.lock.Fd()), syscall.LOCK_UN)
	return s.lock.Close()
}
func (s *Store) withAudit(st state, action, reason string) state {
	st.Audit = append(append([]Audit{}, st.Audit...), Audit{Sequence: len(st.Audit) + 1, Timestamp: time.Now().UTC(), Action: action, Reason: reason, Actor: "local-operator"})
	return st
}
func (s *Store) commit(next state) error {
	if s.failed != nil {
		return s.failed
	}
	if len(next.Audit) > 5000 {
		return ErrQuota
	}
	b, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if len(b) > 50<<20 {
		s.Gate.Set(true)
		return ErrQuota
	}
	f, err := os.CreateTemp(s.dir, ".state-*")
	if err != nil {
		return s.poison(err)
	}
	path := f.Name()
	defer os.Remove(path)
	if err = f.Chmod(0600); err == nil {
		_, err = f.Write(b)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(path, filepath.Join(s.dir, "state.json"))
	}
	if err == nil {
		var d *os.File
		d, err = os.Open(s.dir)
		if err == nil {
			err = d.Sync()
			d.Close()
		}
	}
	if err != nil {
		return s.poison(err)
	}
	s.state = next
	return nil
}
func (s *Store) poison(err error) error {
	s.failed = fmt.Errorf("storage failed; restart and inspect before resuming: %w", err)
	s.Gate.Set(true)
	return s.failed
}
func (s *Store) Healthy() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.failed == nil }

func (s *Store) Run(ctx context.Context, key string, c domain.Config) (Record, bool, error) {
	if err := c.Validate(); err != nil {
		return Record{}, false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failed != nil {
		return Record{}, false, s.failed
	}
	for _, rec := range s.state.Records {
		if rec.Key == key {
			if rec.Result.ConfigSHA != domain.Hash(c) {
				return Record{}, false, ErrConflict
			}
			return rec, true, nil
		}
	}
	if s.Gate.Stopped() {
		return Record{}, false, risk.ErrStopped
	}
	if len(s.state.Records) >= 100 || len(s.state.Audit) >= 5000 {
		return Record{}, false, ErrQuota
	}
	events, sha, err := marketdata.Parse(s.fixture, c.Symbol)
	if err != nil {
		return Record{}, false, err
	}
	start := time.Now()
	result, err := simulation.Run(ctx, c, events, sha, s.Gate)
	if err != nil {
		return Record{}, false, err
	}
	id := make([]byte, 12)
	if _, err = rand.Read(id); err != nil {
		return Record{}, false, err
	}
	rec := Record{ID: hex.EncodeToString(id), Key: key, Created: start.UTC(), Duration: time.Since(start).Microseconds(), Status: "COMPLETED", Runtime: s.environment, Result: result}
	next := s.state
	next.Records = append(append([]Record{}, next.Records...), rec)
	next = s.withAudit(next, "experiment_completed", rec.ID)
	if err = s.commit(next); err != nil {
		return Record{}, false, err
	}
	return rec, false, nil
}
func (s *Store) Records() []Record {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Record{}, s.state.Records...)
}
func (s *Store) Audits() []Audit {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Audit{}, s.state.Audit...)
}
func (s *Store) Control(stopped bool, reason string) error {
	s.controlMu.Lock()
	defer s.controlMu.Unlock()
	if stopped {
		s.Gate.Set(true)
	} // Stops acceptance even while Run holds the persistence mutex.
	s.mu.Lock()
	defer s.mu.Unlock()
	action := "simulation_resumed"
	if stopped {
		action = "emergency_stop"
	}
	if err := s.commit(s.withAudit(s.state, action, reason)); err != nil {
		s.Gate.Set(true)
		return err
	}
	if !stopped {
		s.Gate.Set(false)
	}
	return nil
}
