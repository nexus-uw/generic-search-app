package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nexus-uw/generic-search-app/internal/healthcheck"
	"github.com/nexus-uw/generic-search-app/internal/search"
	"github.com/nexus-uw/generic-search-app/internal/web"
)

import _ "github.com/nexus-uw/generic-search-app/internal/jsonapi"

func main() {
	healthcheckFlag := flag.Bool("healthcheck", false, "probe /healthz on LISTEN_ADDR and exit")
	flag.Parse()

	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = healthcheck.DefaultListenAddr
	}

	if *healthcheckFlag {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := healthcheck.Probe(ctx, addr); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	provider, err := search.OpenFromEnv(search.Config{})
	if err != nil {
		logger.Error("search provider", "err", err, "registered", search.Names())
		os.Exit(1)
	}

	handler := web.New(web.Config{
		Provider:  provider,
		PublicURL: os.Getenv("PUBLIC_URL"),
		AppName:   "Search",
		Logger:    logger,
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", addr)
		errCh <- srv.ListenAndServe()
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped", "err", err)
			os.Exit(1)
		}
	case sig := <-sigCh:
		logger.Info("shutting down", "signal", sig.String())
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			logger.Error("shutdown failed", "err", err)
			os.Exit(1)
		}
	}
}
