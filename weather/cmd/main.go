package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/caricciy/weather/infra/telemetry"
	"github.com/caricciy/weather/internal/infra"
	"github.com/joho/godotenv"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/sdk/metric"
	"google.golang.org/grpc"
)

func init() {
	// Load environment variables
	_ = godotenv.Load()

	// Set default APP_NAME if not set
	if os.Getenv("APP_NAME") == "" {
		os.Setenv("APP_NAME", "weather-api")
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

	// Setup OpenTelemetry metrics
	otelEndpoint := os.Getenv("OTEL_COLLECTOR_ENDPOINT")
	if otelEndpoint == "" {
		otelEndpoint = "otelcol:4317"
	}

	exporter, err := otlpmetricgrpc.New(
		ctx,
		otlpmetricgrpc.WithInsecure(),
		otlpmetricgrpc.WithEndpoint(otelEndpoint),
		otlpmetricgrpc.WithDialOption(grpc.WithBlock()),
	)
	if err != nil {
		log.Fatalf("failed to create OTLP exporter: %v", err)
	}
	defer func() { _ = exporter.Shutdown(ctx) }()

	// Set up the MeterProvider with periodic export
	provider := metric.NewMeterProvider(
		metric.WithReader(metric.NewPeriodicReader(exporter, metric.WithInterval(5*time.Second))),
	)
	defer func() { _ = provider.Shutdown(ctx) }()
	otel.SetMeterProvider(provider)

	// Create a Meter
	meter := otel.Meter("weather-meter")

	// Create a Counter instrument
	counter, err := meter.Int64Counter("weather_api_requests_total")
	if err != nil {
		log.Fatalf("failed to create counter: %v", err)
	}

	// Initialize router
	router := infra.NewAppRouter()

	// Initialize handler via factory
	weatherHandler := infra.NewWeatherHandler()

	// Register routes
	router.Get("/{zipcode}", func(w http.ResponseWriter, r *http.Request) {
		counter.Add(ctx, 1)
		weatherHandler.HandleGetWeatherByCEP(w, r)
	})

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
