package infra

import (
	"github.com/caricciy/zipcode/internal/data"
	"github.com/caricciy/zipcode/internal/handler"
	"github.com/caricciy/zipcode/internal/usecase"
)

// NewZipCodeHandler creates a fully initialized ZipCodeHandler
// with all its dependencies
func NewZipCodeHandler() *handler.ZipCodeHandler {
	// Create repository (data layer)
	weatherService := data.NewWeatherServiceStore()

	// Create use case with injected repository
	zipCodeUC := usecase.NewZipCodeUseCases(weatherService)

	// Create handler with injected use case
	return handler.NewZipCodeHandler(zipCodeUC)
}
