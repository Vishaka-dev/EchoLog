package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Vishaka-dev/EchoLog/internal/config"
	"github.com/Vishaka-dev/EchoLog/internal/health"
	"github.com/Vishaka-dev/EchoLog/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "faild to load configuration: %v\n", err)
		os.Exit(1)
	}
	logger := config.NewLogger(cfg.AppEnv)

	dbCtx, dbCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer dbCancel()

	dbPool, err := database.Connect(dbCtx, cfg)
	if err != nil {
		logger.Error("database intialization failde", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	logger.Info("connected to PostgreSQL successfully")


	mux := http.NewServeMux()
	mux.HandleFunc("/health", health.Handler)
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request){
		if r.Method != http.MethodGet{
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := dbPool.Ping(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, `{"status":"ready"}`)
	})

	server := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	serverError := make(chan error, 1)
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM) // SIGINT -> Ctrl+c, SIGTERM -> when terminating a process

	// server's goroutine
	go func() {
		logger.Info("starting EchoLog API...",
			"port", cfg.AppPort,
			"environment", cfg.AppEnv,
		)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverError <- err
		}
	}()

		select {
		case err := <-serverError:
			logger.Error("HTTP server failed", "error", err)
		case sig := <-stop:
			logger.Info("Shutdown signal received", "signal", sig.String())
		}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
	logger.Info("EchoLog API stopped")
}
