package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/caricciy/zipcode/internal/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockWeatherServiceRepository is a mock of WeatherServiceRepository interface
type MockWeatherServiceRepository struct {
	mock.Mock
}

func (m *MockWeatherServiceRepository) GetWeatherByCEP(ctx context.Context, cep string) (*entity.WeatherResponse, error) {
	args := m.Called(ctx, cep)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entity.WeatherResponse), args.Error(1)
}

func TestGetWeatherInfo_Success(t *testing.T) {
	// Arrange
	mockRepo := new(MockWeatherServiceRepository)
	uc := NewZipCodeUseCases(mockRepo)

	expectedResponse := &entity.WeatherResponse{
		City:       "São Paulo",
		Celsius:    25.0,
		Fahrenheit: 77.0,
		Kelvin:     298.15,
	}

	mockRepo.On("GetWeatherByCEP", mock.Anything, "01310100").
		Return(expectedResponse, nil)

	// Act
	result, err := uc.GetWeatherInfo(context.Background(), "01310100")

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "São Paulo", result.City)
	assert.Equal(t, 25.0, result.Celsius)
	assert.Equal(t, 77.0, result.Fahrenheit)
	assert.Equal(t, 298.15, result.Kelvin)

	mockRepo.AssertExpectations(t)
}

func TestGetWeatherInfo_CEPNotFound(t *testing.T) {
	// Arrange
	mockRepo := new(MockWeatherServiceRepository)
	uc := NewZipCodeUseCases(mockRepo)

	mockRepo.On("GetWeatherByCEP", mock.Anything, "99999999").
		Return(nil, errors.New("weather service returned status 404: can not find zipcode"))

	// Act
	result, err := uc.GetWeatherInfo(context.Background(), "99999999")

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, ErrCEPNotFound, err)

	mockRepo.AssertExpectations(t)
}

func TestGetWeatherInfo_ServiceError(t *testing.T) {
	// Arrange
	mockRepo := new(MockWeatherServiceRepository)
	uc := NewZipCodeUseCases(mockRepo)

	mockRepo.On("GetWeatherByCEP", mock.Anything, "01310100").
		Return(nil, errors.New("internal server error"))

	// Act
	result, err := uc.GetWeatherInfo(context.Background(), "01310100")

	// Assert
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, ErrServiceUnavailable, err)

	mockRepo.AssertExpectations(t)
}

// Table-driven test example
func TestGetWeatherInfo_TableDriven(t *testing.T) {
	tests := []struct {
		name            string
		cep             string
		mockResponse    *entity.WeatherResponse
		mockErr         error
		expectedErr     error
	}{
		{
			name: "success",
			cep:  "01310100",
			mockResponse: &entity.WeatherResponse{
				City:       "São Paulo",
				Celsius:    25.0,
				Fahrenheit: 77.0,
				Kelvin:     298.15,
			},
			mockErr:     nil,
			expectedErr: nil,
		},
		{
			name:         "cep not found",
			cep:          "99999999",
			mockResponse: nil,
			mockErr:      errors.New("weather service returned status 404: can not find zipcode"),
			expectedErr:  ErrCEPNotFound,
		},
		{
			name:         "service unavailable",
			cep:          "01310100",
			mockResponse: nil,
			mockErr:      errors.New("service unavailable"),
			expectedErr:  ErrServiceUnavailable,
		},
		{
			name:         "connection error",
			cep:          "01310100",
			mockResponse: nil,
			mockErr:      errors.New("connection refused"),
			expectedErr:  ErrServiceUnavailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockRepo := new(MockWeatherServiceRepository)
			uc := NewZipCodeUseCases(mockRepo)

			mockRepo.On("GetWeatherByCEP", mock.Anything, tt.cep).
				Return(tt.mockResponse, tt.mockErr)

			// Act
			result, err := uc.GetWeatherInfo(context.Background(), tt.cep)

			// Assert
			if tt.expectedErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, tt.mockResponse.City, result.City)
				assert.Equal(t, tt.mockResponse.Celsius, result.Celsius)
				assert.Equal(t, tt.mockResponse.Fahrenheit, result.Fahrenheit)
				assert.Equal(t, tt.mockResponse.Kelvin, result.Kelvin)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}
