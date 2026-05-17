package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"

	"github/tempServiceOTEL/internal/model"
	"github/tempServiceOTEL/pkg/telemetry"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

type InputService interface {
	Validate(ctx context.Context, cep string) (cleanedCEP string, err error)
}

type inputService struct{}

func NewInputService() InputService {
	return &inputService{}
}

func (s *inputService) Validate(ctx context.Context, cep string) (cleanedCEP string, err error) {
	_, span := otel.Tracer("servico-a").Start(ctx, "validate-cep")
	defer span.End()
	cleaned := regexp.MustCompile("[^0-9]").ReplaceAllString(cep, "")
	if len(cleaned) != 8 {
		return "", model.ErrInvalidCEP
	}
	return cleaned, nil
}

func main() {
	ctx := context.Background()
	shutdown, err := telemetry.InitTelemetry("servico-a")
	if err != nil {
		log.Fatal(err)
	}
	defer shutdown(ctx)

	input := NewInputService()
	serviceBURL := getServiceBURL()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/temperature", func(w http.ResponseWriter, r *http.Request) {
		ctx, span := otel.Tracer("servico-a").Start(r.Context(), "handle-temperature-request")
		defer span.End()

		var req model.CEPRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			handleError(w, model.ErrInvalidCEP)
			return
		}

		cleanedCEP, err := input.Validate(ctx, req.CEP)
		if err != nil {
			handleError(w, err)
			return
		}

		forwarded, err := forwardToServiceB(ctx, serviceBURL, cleanedCEP)
		if err != nil {
			handleError(w, err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(forwarded)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Service A starting on port %s", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), r))
}

func getServiceBURL() string {
	bHost := os.Getenv("SERVICE_B_HOST")
	if bHost == "" {
		bHost = "localhost"
	}
	bPort := os.Getenv("SERVICE_B_PORT")
	if bPort == "" {
		bPort = "8081"
	}
	return fmt.Sprintf("http://%s:%s", bHost, bPort)
}

func forwardToServiceB(ctx context.Context, serviceBURL, cep string) (*model.TemperatureResponse, error) {
	ctx, span := otel.Tracer("servico-a").Start(ctx, "call-service-b")
	defer span.End()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/temperature/%s", serviceBURL, cep), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Service B: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var errResp model.ErrorResponse
		json.NewDecoder(resp.Body).Decode(&errResp)

		switch resp.StatusCode {
		case http.StatusNotFound:
			return nil, model.ErrCEPNotFound
		case http.StatusUnprocessableEntity:
			return nil, model.ErrInvalidCEP
		default:
			return nil, fmt.Errorf("service B error: %s", errResp.Error)
		}
	}

	var result model.TemperatureResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

func handleError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")

	var status int
	var message string

	switch {
	case errors.Is(err, model.ErrInvalidCEP):
		status = http.StatusUnprocessableEntity
		message = "invalid zipcode"
	case errors.Is(err, model.ErrCEPNotFound):
		status = http.StatusNotFound
		message = "zipcode not found"
	default:
		status = http.StatusInternalServerError
		message = err.Error()
	}

	w.WriteHeader(status)
	json.NewEncoder(w).Encode(model.ErrorResponse{Error: message})
}
