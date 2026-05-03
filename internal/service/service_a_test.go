package service

import (
	"testing"

	"github/tempServiceOTEL/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestInputService_Validate_Success(t *testing.T) {
	is := NewInputService()

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"without hyphen", "01310100", "01310100"},
		{"with hyphen", "01310-100", "01310100"},
		{"with spaces", " 01310 100 ", "01310100"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := is.Validate(tt.input)
			assert.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestInputService_Validate_Invalid(t *testing.T) {
	is := NewInputService()

	tests := []string{"1234567", "123456789", "abcdefg", ""}

	for _, cep := range tests {
		result, err := is.Validate(cep)
		assert.Error(t, err)
		assert.Equal(t, model.ErrInvalidCEP, err)
		assert.Empty(t, result)
	}
}