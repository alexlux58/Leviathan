package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"leviathan/internal/experiments"
	"leviathan/internal/management"
)

func main() {
	dataDir := flag.String("data-dir", ".data", "single-writer local experiment directory")
	fixturePath := flag.String("fixture", "testdata/synthetic-v1.csv", "versioned synthetic fixture")
	webDir := flag.String("web-dir", "web/dist", "built React assets")
	flag.Parse()
	token, configured := os.LookupEnv("LEVIATHAN_OPERATOR_TOKEN")
	if !configured {
		token = os.Getenv("AEGIS_OPERATOR_TOKEN") // Compatibility for existing local scripts.
	}
	if len(token) < 24 {
		slog.Error("set LEVIATHAN_OPERATOR_TOKEN to a random token of at least 24 characters (see README)")
		os.Exit(1)
	}
	fixture, err := os.ReadFile(*fixturePath)
	if err != nil {
		slog.Error("fixture unavailable", "error", err)
		os.Exit(1)
	}
	binarySHA := "unavailable"
	if exe, e := os.Executable(); e == nil {
		if f, e := os.Open(exe); e == nil {
			h := sha256.New()
			if _, e = io.Copy(h, f); e == nil {
				binarySHA = hex.EncodeToString(h.Sum(nil))
			}
			f.Close()
		}
	}
	store, err := experiments.Open(*dataDir, fixture, binarySHA)
	if err != nil {
		slog.Error("storage startup failed", "error", err)
		os.Exit(1)
	}
	defer store.Close()
	api := management.New(store, token)
	static := http.FileServer(http.Dir(*webDir))
	api.Web = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && r.Method != "HEAD" {
			http.Error(w, "method not allowed", 405)
			return
		}
		path := filepath.Join(*webDir, filepath.Clean("/"+r.URL.Path))
		info, e := os.Stat(path)
		if e == nil && !info.IsDir() {
			static.ServeHTTP(w, r)
			return
		}
		if strings.Contains(r.URL.Path, ".") {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(*webDir, "index.html"))
	})
	srv := management.Server(api)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-ctx.Done()
		store.Gate.Set(true)
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	slog.Info("starting Leviathan local console", "url", "http://127.0.0.1:8787", "mode", "HISTORICAL_REPLAY", "source", "synthetic-v1", "stopped", true)
	if err = srv.ListenAndServe(); errors.Is(err, http.ErrServerClosed) {
		<-shutdownDone
		return
	}
	slog.Error("HTTP server failed", "error", err)
	os.Exit(1)
}
