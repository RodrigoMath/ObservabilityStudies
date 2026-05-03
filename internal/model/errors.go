package model

import "errors"

var (
	ErrInvalidCEP   = errors.New("invalid CEP format")
	ErrCEPNotFound  = errors.New("CEP not found")
	ErrWeatherAPI   = errors.New("weather API error")
	ErrInvalidInput = errors.New("invalid input")
)