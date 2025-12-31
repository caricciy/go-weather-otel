package entity

import "context"

// WeatherServiceRepository defines the contract for calling the weather service
type WeatherServiceRepository interface {
	GetWeatherByCEP(ctx context.Context, cep string) (*WeatherResponse, error)
}

// WeatherResponse represents the response from weather service
type WeatherResponse struct {
	City       string  `json:"city"`
	Celsius    float64 `json:"temp_C"`
	Fahrenheit float64 `json:"temp_F"`
	Kelvin     float64 `json:"temp_K"`
}
