package entity

import "context"

// CEPRepository defines the contract for CEP data access
type CEPRepository interface {
	GetCEP(ctx context.Context, cep string) (*CEP, error)
}

// WeatherRepository defines the contract for weather data access
type WeatherRepository interface {
	GetWeatherInfo(ctx context.Context, city string) (*WeatherInfo, error)
}

// CEP represents a Brazilian postal code
type CEP struct {
	CEP        string
	Localidade string
	UF         string
}

// WeatherInfo represents weather information
type WeatherInfo struct {
	City       string
	Celsius    float64
	Fahrenheit float64
	Kelvin     float64
}
