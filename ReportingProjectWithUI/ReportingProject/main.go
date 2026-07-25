package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"reporting-service/config"
	delivery "reporting-service/delivery/http"
	"reporting-service/repository/postgres"
	"reporting-service/service"
)

func main() {
	// Initialize structured logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Fetch configurations
	cfg := config.GetConfig()

	// Fetch Database URL from Environment, fallback to config file settings
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
			cfg.Postgres.Username,
			cfg.Postgres.Password,
			cfg.Postgres.Host,
			cfg.Postgres.Port,
			cfg.Postgres.Database,
			cfg.Postgres.SSLMode,
		)
		slog.Warn("DATABASE_URL not set; using connection parameters from config JSON")
	}

	// Initialize Postgres connection pool
	slog.Info("Connecting to PostgreSQL...")
	pool, err := postgres.InitDB(dbURL)
	if err != nil {
		slog.Error("Database connection initialization failed", "error", err)
		os.Exit(1)
	}
	defer func() {
		slog.Info("Closing database connection pool...")
		pool.Close()
	}()
	slog.Info("PostgreSQL connection pool initialized successfully")

	// Wire up Clean Architecture layers
	reportRepo := postgres.NewPostgresReportRepository(pool)
	reportService := service.NewReportService(reportRepo)
	reportHandler := delivery.NewReportHandler(reportService)

	// Set up router and common middleware
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(CorsMiddleware)

	// Mount endpoints
	reportHandler.RegisterRoutes(r)

	// Fetch port, fallback to config file
	port := os.Getenv("PORT")
	if port == "" {
		port = cfg.App.Port
	}
	if port == "" {
		port = "8080"
	}
	addr := fmt.Sprintf(":%s", port)

	server := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// Graceful shutdown channel listener
	shutdownSig := make(chan os.Signal, 1)
	signal.Notify(shutdownSig, os.Interrupt, syscall.SIGTERM)

	go func() {
		slog.Info("Starting HTTP server", "address", addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("HTTP Server execution failed", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for OS signal
	sig := <-shutdownSig
	slog.Info("Shutdown signal received", "signal", sig.String())

	// Shutdown context with 15-second grace period
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("Graceful server shutdown failed", "error", err)
		os.Exit(1)
	}

	slog.Info("Server exited cleanly")
}

// CorsMiddleware injects necessary CORS headers to allow cross-origin requests.
func CorsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
