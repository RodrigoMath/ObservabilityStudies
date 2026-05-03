package service

import (
	"context"
	"errors"
	"testing"

	"github/tempServiceOTEL/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockViaCEPService struct {
	mock.Mock
}

func (m *MockViaCEPService) GetLocation(ctx context.Context, cep string) (*model.ViaCEPResponse, error) {
	args := m.Called(ctx, cep)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.ViaCEPResponse), args.Error(1)
}

type MockOpenMeteoService struct {
	mock.Mock
}

func (m *MockOpenMeteoService) GetTemperatureByLocation(ctx context.Context, city, state string) (*model.TemperatureResponse, error) {
	args := m.Called(ctx, city, state)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.TemperatureResponse), args.Error(1)
}

func TestOrchestrationService_GetTemperatureByCEP_Success(t *testing.T) {
	mockViaCEP := new(MockViaCEPService)
	mockWeather := new(MockOpenMeteoService)

	mockViaCEP.On("GetLocation", mock.Anything, "01310100").Return(&model.ViaCEPResponse{
		Localidade: "São Paulo",
		Uf:         "SP",
	}, nil)

	mockWeather.On("GetTemperatureByLocation", mock.Anything, "São Paulo", "SP").Return(&model.TemperatureResponse{
		TempC: 25.0,
		TempF: 77.0,
		TempK: 298.15,
	}, nil)

	os := NewOrchestrationService(mockViaCEP, mockWeather)
	result, err := os.GetTemperatureByCEP(context.Background(), "01310100")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "São Paulo", result.City)
	assert.InDelta(t, 25.0, result.TempC, 0.01)
	mockViaCEP.AssertExpectations(t)
	mockWeather.AssertExpectations(t)
}

func TestOrchestrationService_GetTemperatureByCEP_CEPNotFound(t *testing.T) {
	mockViaCEP := new(MockViaCEPService)
	mockWeather := new(MockOpenMeteoService)

	mockViaCEP.On("GetLocation", mock.Anything, "00000000").Return(nil, model.ErrCEPNotFound)

	os := NewOrchestrationService(mockViaCEP, mockWeather)
	result, err := os.GetTemperatureByCEP(context.Background(), "00000000")

	assert.Error(t, err)
	assert.Equal(t, model.ErrCEPNotFound, err)
	assert.Nil(t, result)
	mockViaCEP.AssertExpectations(t)
}

func TestOrchestrationService_GetTemperatureByCEP_WeatherError(t *testing.T) {
	mockViaCEP := new(MockViaCEPService)
	mockWeather := new(MockOpenMeteoService)

	mockViaCEP.On("GetLocation", mock.Anything, "01310100").Return(&model.ViaCEPResponse{
		Localidade: "São Paulo",
		Uf:         "SP",
	}, nil)

	mockWeather.On("GetTemperatureByLocation", mock.Anything, "São Paulo", "SP").Return(nil, errors.New("weather API error"))

	os := NewOrchestrationService(mockViaCEP, mockWeather)
	result, err := os.GetTemperatureByCEP(context.Background(), "01310100")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "weather service failed")
	assert.Nil(t, result)
	mockViaCEP.AssertExpectations(t)
	mockWeather.AssertExpectations(t)
}