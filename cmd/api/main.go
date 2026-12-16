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
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "faild to load configuration: %v\n", err)
		os.Exit(1)
	}
	logger := config.NewLogger(cfg.AppEnv)
	mux := http.NewServeMux()
	mux.HandleFunc("/health", health.Handler)

	server := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	// server's goroutine
	go func() {
		logger.Info("starting EchoLog API...",
			"port", cfg.AppPort,
			"environment", cfg.AppEnv,
		)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server failed", "error", err)
			os.Exit(1)
		}
	}()
	// wait for an os shutdown signal with stop channel
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM) // SIGINT -> Ctrl+c, SIGTERM -> when terminating a process
	<-stop

	logger.Info("shutdonw signal received")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
	}
	logger.Info("EchoLog API stopped")
}
