package infra

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
)

// NewHttpServer initializes a new HTTP server with configurations
func NewHttpServer(handler *chi.Mux) *http.Server {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8001"
	}

	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", port),
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return server
}

// WaitForShutdown listens for OS signals and gracefully shuts down the server
func WaitForShutdown(server *http.Server) {
	// Create a channel to listen for OS signals
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Wait for the shutdown signal
	<-shutdown

	// Initiate graceful shutdown
	log.Println("Received shutdown signal, shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	log.Println("Server gracefully stopped")
}
