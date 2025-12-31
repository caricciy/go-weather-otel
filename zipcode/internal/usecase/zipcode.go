package usecase

import (
	"context"
	"errors"

	"github.com/caricciy/zipcode/internal/entity"
)

// Custom domain errors
var (
	ErrInvalidCEP  = errors.New("invalid zipcode")
	ErrCEPNotFound = errors.New("can not find zipcode")
	ErrServiceUnavailable = errors.New("weather service unavailable")
)

type ZipCodeUseCases struct {
	weatherService entity.WeatherServiceRepository
}

func NewZipCodeUseCases(weatherService entity.WeatherServiceRepository) *ZipCodeUseCases {
	return &ZipCodeUseCases{
		weatherService: weatherService,
	}
}

// GetWeatherInfo retrieves weather information for a given CEP
func (s *ZipCodeUseCases) GetWeatherInfo(ctx context.Context, cep string) (*entity.WeatherResponse, error) {
	// Fetch information from weather service
	weather, err := s.weatherService.GetWeatherByCEP(ctx, cep)
	if err != nil {
		// Map service errors to domain errors
		if err.Error() == "weather service returned status 404: can not find zipcode" {
			return nil, ErrCEPNotFound
		}
		return nil, ErrServiceUnavailable
	}

	return weather, nil
}
