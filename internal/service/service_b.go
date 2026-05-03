package service

import (
	"context"
	"fmt"

	"github/tempServiceOTEL/internal/model"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

type OrchestrationService interface {
	GetTemperatureByCEP(ctx context.Context, cep string) (*model.TemperatureResponse, error)
}

type orchestrationService struct {
	viacep  ViaCEPService
	weather OpenMeteoService
}

func NewOrchestrationService(viacep ViaCEPService, weather OpenMeteoService) OrchestrationService {
	return &orchestrationService{
		viacep:  viacep,
		weather: weather,
	}
}

func (s *orchestrationService) GetTemperatureByCEP(ctx context.Context, cep string) (*model.TemperatureResponse, error) {
	_, span := otel.Tracer("servico-b").Start(ctx, "get-temperature-by-cep")
	defer span.End()

	location, err := s.viacep.GetLocation(ctx, cep)
	if err != nil {
		return nil, err
	}

	temp, err := s.weather.GetTemperatureByLocation(ctx, location.Localidade, location.Uf)
	if err != nil {
		return nil, fmt.Errorf("weather service failed: %w", err)
	}

	return &model.TemperatureResponse{
		City:  location.Localidade,
		TempC: temp.TempC,
		TempF: temp.TempF,
		TempK: temp.TempK,
	}, nil
}

var _ trace.Tracer