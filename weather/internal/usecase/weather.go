package usecase

import (
	"context"
	"errors"

	"github.com/caricciy/weather/internal/entity"
	"go.opentelemetry.io/otel"
)

// Custom domain errors
var (
	ErrInvalidCEP           = errors.New("invalid zipcode")
	ErrCEPNotFound          = errors.New("can not find zipcode")
	ErrCouldNotFetchCEP     = errors.New("could not fetch cep information")
	ErrCouldNotFetchWeather = errors.New("could not fetch weather information")
	ErrWeatherNotFound      = errors.New("weather information not found")
)

type WeatherUseCases struct {
	cepRepository     entity.CEPRepository
	weatherRepository entity.WeatherRepository
}

func NewWeatherUseCases(
	cepRepository entity.CEPRepository,
	weatherRepository entity.WeatherRepository,
) *WeatherUseCases {
	return &WeatherUseCases{
		cepRepository:     cepRepository,
		weatherRepository: weatherRepository,
	}
}

// GetWeatherByCEP retrieves weather information based on the provided CEP (postal code)
func (s *WeatherUseCases) GetWeatherByCEP(ctx context.Context, cep string) (*entity.WeatherInfo, error) {
	ctx, span := otel.GetTracerProvider().Tracer("weather").Start(ctx, "weather-command")
	defer span.End()

	// 1. Input validation is done in the handler (basic format)
	// Here we just fetch the data

	// 2. Fetch CEP via repository
	cepData, err := s.cepRepository.GetCEP(ctx, cep)
	if err != nil {
		// If error contains "not found", return specific error
		if err.Error() == "cep not found" {
			return nil, ErrCEPNotFound
		}
		return nil, ErrCouldNotFetchCEP
	}

	// 3. Validate result
	if cepData.Localidade == "" {
		return nil, ErrCEPNotFound
	}

	// 4. Fetch weather via repository
	ctx, tempSpan := otel.GetTracerProvider().Tracer("weather").Start(ctx, "weather-temp-conversion")
	weatherInfo, err := s.weatherRepository.GetWeatherInfo(ctx, cepData.Localidade)
	tempSpan.End()
	if err != nil {
		return nil, ErrCouldNotFetchWeather
	}

	// 5. Validar resultado
	if weatherInfo.Celsius == 0 && weatherInfo.Fahrenheit == 0 {
		return nil, ErrWeatherNotFound
	}

	// 6. Return result (Kelvin was already calculated in the repository)
	return weatherInfo, nil
}
