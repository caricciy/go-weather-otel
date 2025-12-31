package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/caricciy/zipcode/internal/usecase"
	"github.com/caricciy/zipcode/internal/util"
	"go.opentelemetry.io/otel"
)

// Request DTOs
type checkCEPRequest struct {
	CEP string `json:"cep"`
}

// Response DTOs
type errorResponse struct {
	Message string `json:"message"`
}

type ZipCodeHandler struct {
	useCases *usecase.ZipCodeUseCases
}

func NewZipCodeHandler(useCases *usecase.ZipCodeUseCases) *ZipCodeHandler {
	return &ZipCodeHandler{
		useCases: useCases,
	}
}

// HandleCheckCEP handles the request to check CEP and get weather
func (h *ZipCodeHandler) HandleCheckCEP(w http.ResponseWriter, r *http.Request) {
	// 1. Create context with timeout
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	// OpenTelemetry tracing
	ctx, span := otel.GetTracerProvider().Tracer("zipcode").Start(ctx, "zipcode")
	defer span.End()

	// 2. Decode request body
	var req checkCEPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.SendJSON(w, errorResponse{"invalid zipcode"}, http.StatusUnprocessableEntity)
		return
	}
	defer r.Body.Close()

	// 3. Basic format validation
	if !util.CheckCEPIsValid(req.CEP) {
		util.SendJSON(w, errorResponse{"invalid zipcode"}, http.StatusUnprocessableEntity)
		return
	}

	// 4. Call use case
	weather, err := h.useCases.GetWeatherInfo(ctx, req.CEP)

	// 5. Handle errors and map to HTTP status
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrInvalidCEP):
			util.SendJSON(w, errorResponse{"invalid zipcode"}, http.StatusUnprocessableEntity)
		case errors.Is(err, usecase.ErrCEPNotFound):
			util.SendJSON(w, errorResponse{"can not find zipcode"}, http.StatusNotFound)
		default:
			util.SendJSON(w, errorResponse{"internal server error"}, http.StatusInternalServerError)
		}
		return
	}

	// 6. Send response (use entity directly as it already has correct JSON tags)
	util.SendJSON(w, weather, http.StatusOK)
}
