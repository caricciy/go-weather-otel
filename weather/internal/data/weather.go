package data

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"

	"github.com/caricciy/weather/internal/entity"
	"go.opentelemetry.io/otel"
)

// WeatherAPI specific DTO
type weatherDTO struct {
	Location struct {
		Name      string  `json:"name"`
		Region    string  `json:"region"`
		Country   string  `json:"country"`
		Lat       float64 `json:"lat"`
		Lon       float64 `json:"lon"`
		TzID      string  `json:"tz_id"`
		LocalTime string  `json:"localtime"`
	} `json:"location"`
	Current struct {
		TempC     float64 `json:"temp_c"`
		TempF     float64 `json:"temp_f"`
		Condition struct {
			Text string `json:"text"`
			Icon string `json:"icon"`
		} `json:"condition"`
		WindKph  float64 `json:"wind_kph"`
		Humidity int     `json:"humidity"`
	} `json:"current"`
}

type WeatherApiStore struct {
	apiKey         string
	targetEndpoint string
}

func NewWeatherApiStore() *WeatherApiStore {
	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		apiKey = "b95773e12eee4a5495943142240505" // fallback to original hardcoded value
	}

	return &WeatherApiStore{
		apiKey:         apiKey,
		targetEndpoint: "https://api.weatherapi.com/v1/current.json?key=%s&q=%s&aqi=no",
	}
}

// GetWeatherInfo implements entity.WeatherRepository
func (w *WeatherApiStore) GetWeatherInfo(ctx context.Context, city string) (*entity.WeatherInfo, error) {
	ctx, span := otel.GetTracerProvider().Tracer("weather").Start(ctx, "weather-query")
	defer span.End()

	// Escapar parâmetros
	escapedCity := url.QueryEscape(city)
	requestURL := fmt.Sprintf(w.targetEndpoint, w.apiKey, escapedCity)

	// Criar request
	req, err := http.NewRequestWithContext(ctx, "GET", requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Executar request
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}

	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	// Validar status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch Weather: received status code %d", resp.StatusCode)
	}

	// Decodificar DTO
	var weatherData weatherDTO
	if err := json.NewDecoder(resp.Body).Decode(&weatherData); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Convert to entity (with Kelvin calculation)
	kelvin := weatherData.Current.TempC + 273.15

	return &entity.WeatherInfo{
		City:       weatherData.Location.Name,
		Celsius:    weatherData.Current.TempC,
		Fahrenheit: weatherData.Current.TempF,
		Kelvin:     kelvin,
	}, nil
}
