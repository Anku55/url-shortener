package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Anku55/url-shortener/internal/config"
	"github.com/Anku55/url-shortener/internal/handler"
	applog "github.com/Anku55/url-shortener/internal/logger"
	"github.com/Anku55/url-shortener/internal/middleware"
	"github.com/Anku55/url-shortener/internal/service"
	"github.com/Anku55/url-shortener/internal/storage"
)

func main() {
	if err := run(); err != nil {
		log.Printf("Application exited with error: %v", err)
		os.Exit(1)
	}
}

func run() error {
	dbCfg, err := config.LoadDatabaseConfig()
	if err != nil {
		return fmt.Errorf("failed to load database config: %w", err)
	}

	initCtx, initCancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	pool, err := storage.NewPostgresPool(initCtx, dbCfg.URL)
	initCancel()

	if err != nil {
		return fmt.Errorf("failed to initialize postgres pool: %w", err)
	}
	defer pool.Close()

	store := storage.NewPostgresStorage(pool)

	appLogger := applog.New(slog.LevelInfo)

	urlService := service.NewURLService(store, service.GenerateShortCode)
	urlHandler := handler.NewURLHandler(urlService, appLogger)
	healthHandler := handler.NewHealthHandler(pool)

	mux := http.NewServeMux()

	mux.HandleFunc("/shorten", urlHandler.Shorten)
	mux.HandleFunc("/", urlHandler.Redirect)
	mux.HandleFunc("/health", healthHandler.Health)
	mux.HandleFunc("/ready", healthHandler.Ready)

	server := &http.Server{
		Addr: ":8080",
		Handler: middleware.RequestIDMiddleware(
			middleware.LoggingMiddleware(appLogger)(mux),
		),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signalCh)

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("Starting server on %s", server.Addr)

		if err := server.ListenAndServe(); err != nil &&
			!errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()
	var serveErr error

	select {
	case sig := <-signalCh:
		log.Printf("Received termination signal: %v", sig)

	case serveErr = <-serverErr:
		log.Printf("HTTP server failed: %v", serveErr)
	}

	log.Println("Initiating graceful HTTP shutdown...")

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	shutdownErr := server.Shutdown(shutdownCtx)
	shutdownCancel()

	if shutdownErr != nil {
		log.Printf("Graceful shutdown failed: %v", shutdownErr)
		if closeErr := server.Close(); closeErr != nil {
			return fmt.Errorf(
				"graceful shutdown failed: %v; forced close failed: %w",
				shutdownErr,
				closeErr,
			)
		}
	}
	if serveErr != nil {
		return fmt.Errorf("HTTP server failed: %w", serveErr)
	}

	log.Println("HTTP server stopped successfully")

	return nil
}
