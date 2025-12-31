package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"

	"github.com/caricciy/zipcode/internal/infra"
	"github.com/caricciy/zipcode/telemetry"
	"github.com/joho/godotenv"
)

func init() {
	// Load environment variables
	_ = godotenv.Load()

	// Set default APP_NAME if not set
	if os.Getenv("APP_NAME") == "" {
		os.Setenv("APP_NAME", "zipcode-api")
	}

	// Configure structured logger
	logOpts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}

	l := slog.New(slog.NewJSONHandler(os.Stdout, logOpts))
	l = l.With(slog.String("app_name", os.Getenv("APP_NAME")))
	slog.SetDefault(l)
}

func main() {
	if err := run(); err != nil {
		log.Fatalln(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// Setup OpenTelemetry tracer
	shutdown, err := telemetry.SetupProvider(ctx, os.Getenv("APP_NAME"))
	if err != nil {
		return err
	}
	defer func() {
		if err := shutdown(ctx); err != nil {
			log.Printf("Error shutting down tracer provider: %v", err)
		}
	}()

	// Initialize router
	router := infra.NewAppRouter()

	// Initialize handler via factory
	zipCodeHandler := infra.NewZipCodeHandler()

	// Register routes
	router.Post("/", zipCodeHandler.HandleCheckCEP)

	// Create server
	server := infra.NewHttpServer(router)

	// Start the server in a goroutine
	go func() {
		log.Printf("Starting server on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Could not listen on %s: %v\n", server.Addr, err)
		}
	}()

	// Wait for shutdown signal
	infra.WaitForShutdown(server)

	return nil
}
