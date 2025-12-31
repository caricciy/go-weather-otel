package infra

import (
	"net/http"
	"time"

	"github.com/caricciy/weather/internal/util"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// NewAppRouter creates and configures the application router
func NewAppRouter() *chi.Mux {
	router := chi.NewRouter()

	// Add middleware
	router.Use(
		middleware.Logger,
		middleware.Recoverer,
		middleware.RequestID,
		middleware.RealIP,
		middleware.Timeout(30*time.Second),
	)

	// Health check route
	router.Get("/health", healthCheck)

	return router
}

// healthCheck handler
func healthCheck(w http.ResponseWriter, r *http.Request) {
	status := map[string]string{
		"status": "UP",
	}
	util.SendJSON(w, status, http.StatusOK)
}
