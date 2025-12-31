package handler

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/caricciy/weather/internal/usecase"
	"github.com/caricciy/weather/internal/util"
	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

// Response DTOs
type getWeatherByCEPResponse struct {
	City       string  `json:"city"`
	Celsius    float64 `json:"temp_C"`
	Fahrenheit float64 `json:"temp_F"`
	Kelvin     float64 `json:"temp_K"`
}

type errorResponse struct {
	Message string `json:"message"`
}

type WeatherHandler struct {
	useCases *usecase.WeatherUseCases
}

func NewWeatherHandler(useCases *usecase.WeatherUseCases) *WeatherHandler {
	return &WeatherHandler{
		useCases: useCases,
	}
}

// HandleGetWeatherByCEP handles the request to get weather by CEP
func (h *WeatherHandler) HandleGetWeatherByCEP(w http.ResponseWriter, r *http.Request) {
	// 1. Create context with timeout
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// Propagate OpenTelemetry context
	ctx = otel.GetTextMapPropagator().Extract(ctx, propagation.HeaderCarrier(r.Header))
	ctx, span := otel.GetTracerProvider().Tracer("weather").Start(ctx, "weather")
	defer span.End()

	// 2. Extract parameters
	paramCEP := chi.URLParam(r, "zipcode")

	// 3. Basic format validation
	if !util.CheckCEPIsValid(paramCEP) {
		util.SendJSON(w, errorResponse{"invalid zipcode"}, http.StatusUnprocessableEntity)
		return
	}

	// 4. Call use case
	weather, err := h.useCases.GetWeatherByCEP(ctx, paramCEP)

	// 5. Handle errors and map to HTTP status
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrInvalidCEP):
			util.SendJSON(w, errorResponse{"invalid zipcode"}, http.StatusUnprocessableEntity)
		case errors.Is(err, usecase.ErrCEPNotFound):
			util.SendJSON(w, errorResponse{"can not find zipcode"}, http.StatusNotFound)
		default:
			util.SendJSON(w, errorResponse{"An unexpected error occurred"}, http.StatusInternalServerError)
		}
		return
	}

	// 6. Build and send response
	response := getWeatherByCEPResponse{
		City:       weather.City,
		Celsius:    weather.Celsius,
		Fahrenheit: weather.Fahrenheit,
		Kelvin:     weather.Kelvin,
	}

	util.SendJSON(w, response, http.StatusOK)
}
