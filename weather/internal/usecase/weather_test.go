package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/caricciy/weather/internal/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockCEPRepository is a mock of CEPRepository interface
type MockCEPRepository struct {
	mock.Mock
}

func (m *MockCEPRepository) GetCEP(ctx context.Context, cep string) (*entity.CEP, error) {
	args := m.Called(ctx, cep)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.CEP), args.Error(1)
}

// MockWeatherRepository is a mock of WeatherRepository interface
type MockWeatherRepository struct {
	mock.Mock
}

func (m *MockWeatherRepository) GetWeatherInfo(ctx context.Context, city string) (*entity.WeatherInfo, error) {
	args := m.Called(ctx, city)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.WeatherInfo), args.Error(1)
}

func TestGetWeatherByCEP_Success(t *testing.T) {
	// Arrange
	mockCEPRepo := new(MockCEPRepository)
	mockWeatherRepo := new(MockWeatherRepository)
	uc := NewWeatherUseCases(mockCEPRepo, mockWeatherRepo)

	expectedCEP := &entity.CEP{
		CEP:        "01310100",
		Localidade: "São Paulo",
		UF:         "SP",
	}

	expectedWeather := &entity.WeatherInfo{
		City:       "São Paulo",
		Celsius:    25.0,
		Fahrenheit: 77.0,
		Kelvin:     298.15,
	}

	mockCEPRepo.On("GetCEP", mock.Anything, "01310100").
		Return(expectedCEP, nil)
	mockWeatherRepo.On("GetWeatherInfo", mock.Anything, "São Paulo").
		Return(expectedWeather, nil)

	// Act
	result, err := uc.GetWeatherByCEP(context.Background(), "01310100")

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "São Paulo", result.City)
	assert.Equal(t, 25.0, result.Celsius)
	assert.Equal(t, 77.0, result.Fahrenheit)
	assert.Equal(t, 298.15, result.Kelvin)

	mockCEPRepo.AssertExpectations(t)
	mockWeatherRepo.AssertExpectations(t)
}

func TestGetWeatherByCEP_CEPNotFound(t *testing.T) {
	// Arrange
	mockCEPRepo := new(MockCEPRepository)
	mockWeatherRepo := new(MockWeatherRepository)
	uc := NewWeatherUseCases(mockCEPRepo, mockWeatherRepo)

	mockCEPRepo.On("GetCEP", mock.Anything, "99999999").
		Return(nil, errors.New("cep not found"))

	// Act
	result, err := uc.GetWeatherByCEP(context.Background(), "99999999")

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, ErrCEPNotFound, err)

	mockCEPRepo.AssertExpectations(t)
}

func TestGetWeatherByCEP_CEPWithEmptyLocalidade(t *testing.T) {
	// Arrange
	mockCEPRepo := new(MockCEPRepository)
	mockWeatherRepo := new(MockWeatherRepository)
	uc := NewWeatherUseCases(mockCEPRepo, mockWeatherRepo)

	cepWithEmptyLocalidade := &entity.CEP{
		CEP:        "01310100",
		Localidade: "", // Empty
		UF:         "SP",
	}

	mockCEPRepo.On("GetCEP", mock.Anything, "01310100").
		Return(cepWithEmptyLocalidade, nil)

	// Act
	result, err := uc.GetWeatherByCEP(context.Background(), "01310100")

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, ErrCEPNotFound, err)

	mockCEPRepo.AssertExpectations(t)
}

func TestGetWeatherByCEP_WeatherServiceError(t *testing.T) {
	// Arrange
	mockCEPRepo := new(MockCEPRepository)
	mockWeatherRepo := new(MockWeatherRepository)
	uc := NewWeatherUseCases(mockCEPRepo, mockWeatherRepo)

	expectedCEP := &entity.CEP{
		CEP:        "01310100",
		Localidade: "São Paulo",
		UF:         "SP",
	}

	mockCEPRepo.On("GetCEP", mock.Anything, "01310100").
		Return(expectedCEP, nil)
	mockWeatherRepo.On("GetWeatherInfo", mock.Anything, "São Paulo").
		Return(nil, errors.New("weather service error"))

	// Act
	result, err := uc.GetWeatherByCEP(context.Background(), "01310100")

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, ErrCouldNotFetchWeather, err)

	mockCEPRepo.AssertExpectations(t)
	mockWeatherRepo.AssertExpectations(t)
}

// Table-driven test example
func TestGetWeatherByCEP_TableDriven(t *testing.T) {
	tests := []struct {
		name           string
		cep            string
		mockCEP        *entity.CEP
		mockCEPErr     error
		mockWeather    *entity.WeatherInfo
		mockWeatherErr error
		expectedErr    error
		shouldCallWeather bool
	}{
		{
			name: "success",
			cep:  "01310100",
			mockCEP: &entity.CEP{
				CEP:        "01310100",
				Localidade: "São Paulo",
				UF:         "SP",
			},
			mockCEPErr: nil,
			mockWeather: &entity.WeatherInfo{
				City:       "São Paulo",
				Celsius:    25.0,
				Fahrenheit: 77.0,
				Kelvin:     298.15,
			},
			mockWeatherErr:    nil,
			expectedErr:       nil,
			shouldCallWeather: true,
		},
		{
			name:              "cep not found",
			cep:               "99999999",
			mockCEP:           nil,
			mockCEPErr:        errors.New("cep not found"),
			expectedErr:       ErrCEPNotFound,
			shouldCallWeather: false,
		},
		{
			name: "empty localidade",
			cep:  "01310100",
			mockCEP: &entity.CEP{
				CEP:        "01310100",
				Localidade: "",
				UF:         "SP",
			},
			mockCEPErr:        nil,
			expectedErr:       ErrCEPNotFound,
			shouldCallWeather: false,
		},
		{
			name: "weather service error",
			cep:  "01310100",
			mockCEP: &entity.CEP{
				CEP:        "01310100",
				Localidade: "São Paulo",
				UF:         "SP",
			},
			mockCEPErr:        nil,
			mockWeather:       nil,
			mockWeatherErr:    errors.New("weather service error"),
			expectedErr:       ErrCouldNotFetchWeather,
			shouldCallWeather: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockCEPRepo := new(MockCEPRepository)
			mockWeatherRepo := new(MockWeatherRepository)
			uc := NewWeatherUseCases(mockCEPRepo, mockWeatherRepo)

			mockCEPRepo.On("GetCEP", mock.Anything, tt.cep).
				Return(tt.mockCEP, tt.mockCEPErr)

			if tt.shouldCallWeather {
				mockWeatherRepo.On("GetWeatherInfo", mock.Anything, mock.Anything).
					Return(tt.mockWeather, tt.mockWeatherErr)
			}

			// Act
			result, err := uc.GetWeatherByCEP(context.Background(), tt.cep)

			// Assert
			if tt.expectedErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.mockWeather.City, result.City)
				assert.Equal(t, tt.mockWeather.Celsius, result.Celsius)
			}

			mockCEPRepo.AssertExpectations(t)
			if tt.shouldCallWeather {
				mockWeatherRepo.AssertExpectations(t)
			}
		})
	}
}
