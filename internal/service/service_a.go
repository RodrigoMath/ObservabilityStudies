package service

import (
	"regexp"

	"github/tempServiceOTEL/internal/model"
)

type InputService interface {
	Validate(cep string) (cleanedCEP string, err error)
}

type inputService struct{}

func NewInputService() InputService {
	return &inputService{}
}

func (s *inputService) Validate(cep string) (cleanedCEP string, err error) {
	cleaned := regexp.MustCompile("[^0-9]").ReplaceAllString(cep, "")
	if len(cleaned) != 8 {
		return "", model.ErrInvalidCEP
	}
	return cleaned, nil
}