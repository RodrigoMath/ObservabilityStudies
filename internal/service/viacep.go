package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github/tempServiceOTEL/internal/model"
	"go.opentelemetry.io/otel"
)

type ViaCEPService interface {
	GetLocation(ctx context.Context, cep string) (*model.ViaCEPResponse, error)
}

type viacepService struct {
	client  *http.Client
	baseURL string
}

func NewViaCEPService() ViaCEPService {
	return &viacepService{
		client:  &http.Client{},
		baseURL: "https://viacep.com.br/ws",
	}
}

func (s *viacepService) GetLocation(ctx context.Context, cep string) (*model.ViaCEPResponse, error) {
	_, span := otel.Tracer("servico-b").Start(ctx, "get-location-viacep")
	defer span.End()

	url := fmt.Sprintf("%s/%s/json", s.baseURL, cep)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call ViaCEP API: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result model.ViaCEPResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if result.Erro {
		return nil, model.ErrCEPNotFound
	}

	return &result, nil
}