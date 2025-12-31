package infra

import (
	"github.com/caricciy/weather/internal/data"
	"github.com/caricciy/weather/internal/handler"
	"github.com/caricciy/weather/internal/usecase"
)

// NewWeatherHandler creates a fully initialized WeatherHandler
// with all its dependencies
func NewWeatherHandler() *handler.WeatherHandler {
	// Create repositories (data layer)
	cepRepo := data.NewViaCEPStore()
	weatherRepo := data.NewWeatherApiStore()

	// Create use case with injected repositories
	weatherUC := usecase.NewWeatherUseCases(cepRepo, weatherRepo)

	// Create handler with injected use case
	return handler.NewWeatherHandler(weatherUC)
}
