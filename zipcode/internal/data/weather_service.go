package data

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/caricciy/zipcode/internal/entity"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

type WeatherServiceStore struct {
	serviceURL string
}

func NewWeatherServiceStore() *WeatherServiceStore {
	serviceURL := os.Getenv("WEATHER_SERVICE_URL")
	if serviceURL == "" {
		serviceURL = "http://weather-api:8001"
	}

	return &WeatherServiceStore{
		serviceURL: serviceURL,
	}
}

// GetWeatherByCEP implements entity.WeatherServiceRepository
func (s *WeatherServiceStore) GetWeatherByCEP(ctx context.Context, cep string) (*entity.WeatherResponse, error) {
	url := fmt.Sprintf("%s/%s", s.serviceURL, cep)

	// Create request with context and trace propagation
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Propagate OpenTelemetry context
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))

	// Execute request
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}

	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	// Handle HTTP errors
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("weather service returned status %d: %s", resp.StatusCode, string(body))
	}

	// Decode response
	var weatherData entity.WeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&weatherData); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &weatherData, nil
}
