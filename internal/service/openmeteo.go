package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github/tempServiceOTEL/internal/model"
	"go.opentelemetry.io/otel"
)

type OpenMeteoService interface {
	GetTemperatureByLocation(ctx context.Context, city, state string) (*model.TemperatureResponse, error)
}

type openMeteoService struct {
	client         *http.Client
	geocodeBaseURL string
	weatherBaseURL string
}

type geocodeResponse struct {
	Results []struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Name      string  `json:"name"`
		Admin1    string  `json:"admin1"`
		Country   string  `json:"country"`
	} `json:"results"`
}

type openMeteoResponse struct {
	CurrentWeather struct {
		Temperature   float64 `json:"temperature"`
		Windspeed     float64 `json:"windspeed"`
		WindDirection float64 `json:"winddirection"`
		WeatherCode   int     `json:"weathercode"`
		Time          string  `json:"time"`
	} `json:"current_weather"`
}

func NewOpenMeteoService() OpenMeteoService {
	return &openMeteoService{
		client:         &http.Client{},
		geocodeBaseURL: "https://geocoding-api.open-meteo.com/v1/search",
		weatherBaseURL: "https://api.open-meteo.com/v1/forecast",
	}
}

func (s *openMeteoService) GetTemperatureByLocation(ctx context.Context, city, state string) (*model.TemperatureResponse, error) {
	ctx, span := otel.Tracer("servico-b").Start(ctx, "geocode-and-get-weather")
	defer span.End()

	lat, lon, err := s.geocode(ctx, city, state)
	if err != nil {
		return nil, err
	}

	return s.getWeather(ctx, lat, lon)
}

func (s *openMeteoService) geocode(ctx context.Context, city, state string) (float64, float64, error) {
	ctx, span := otel.Tracer("servico-b").Start(ctx, "geocode-city")
	defer span.End()

	params := url.Values{}
	params.Set("name", city)
	params.Set("count", "1")
	params.Set("language", "pt")
	params.Set("format", "json")

	fullURL := fmt.Sprintf("%s?%s", s.geocodeBaseURL, params.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to create geocode request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to call geocoding API: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to read geocoding response: %w", err)
	}

	var geocodeResp geocodeResponse
	if err := json.Unmarshal(body, &geocodeResp); err != nil {
		return 0, 0, fmt.Errorf("failed to decode geocoding response: %w", err)
	}

	if len(geocodeResp.Results) == 0 {
		return 0, 0, model.ErrCEPNotFound
	}

	return geocodeResp.Results[0].Latitude, geocodeResp.Results[0].Longitude, nil
}

func (s *openMeteoService) getWeather(ctx context.Context, latitude, longitude float64) (*model.TemperatureResponse, error) {
	ctx, span := otel.Tracer("servico-b").Start(ctx, "get-weather")
	defer span.End()

	params := url.Values{}
	params.Set("latitude", fmt.Sprintf("%.4f", latitude))
	params.Set("longitude", fmt.Sprintf("%.4f", longitude))
	params.Set("current_weather", "true")
	params.Set("timezone", "auto")

	fullURL := fmt.Sprintf("%s?%s", s.weatherBaseURL, params.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create weather request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call Open-Meteo API: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Open-Meteo API returned status %d: %s", resp.StatusCode, string(body))
	}

	var weatherResp openMeteoResponse
	if err := json.Unmarshal(body, &weatherResp); err != nil {
		return nil, fmt.Errorf("failed to decode weather response: %w", err)
	}

	tempC := weatherResp.CurrentWeather.Temperature
	tempF := tempC*9/5 + 32
	tempK := tempC + 273.15

	return &model.TemperatureResponse{
		TempC: tempC,
		TempF: tempF,
		TempK: tempK,
	}, nil
}