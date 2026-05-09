package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"

	"github/tempServiceOTEL/internal/model"
	"github/tempServiceOTEL/internal/service"
	"github/tempServiceOTEL/pkg/telemetry"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

func main() {
	ctx := context.Background()
	shutdown, err := telemetry.InitTelemetry("servico-b")
	if err != nil {
		log.Fatal(err)
	}
	defer shutdown(ctx)

	viacep := service.NewViaCEPService()
	weatherAPI := service.NewOpenMeteoService()
	orchestration := service.NewOrchestrationService(viacep, weatherAPI)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/temperature/{cep}", func(w http.ResponseWriter, r *http.Request) {
		ctx := otel.GetTextMapPropagator().Extract(r.Context(), propagation.HeaderCarrier(r.Header))
		ctx, span := otel.Tracer("servico-b").Start(ctx, "handle-temperature-request")
		defer span.End()

		cep := chi.URLParam(r, "cep")

		temp, err := orchestration.GetTemperatureByCEP(ctx, cep)
		if err != nil {
			log.Printf("Error getting temperature: %v", err)
			handleError(w, err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(temp)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Service B starting on port %s", port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), r))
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
