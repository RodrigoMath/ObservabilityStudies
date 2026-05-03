package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github/tempServiceOTEL/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestViaCEPService_GetLocation_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"cep": "01310-100",
			"logradouro": "Rua Augusta",
			"localidade": "São Paulo",
			"uf": "SP"
		}`))
	}))
	defer server.Close()

	vs := &viacepService{
		client:  http.DefaultClient,
		baseURL: server.URL,
	}

	result, err := vs.GetLocation(context.Background(), "01310100")

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "01310-100", result.Cep)
	assert.Equal(t, "São Paulo", result.Localidade)
	assert.Equal(t, "SP", result.Uf)
}

func TestViaCEPService_GetLocation_NotFound(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"erro": true}`))
	}))
	defer server.Close()

	vs := &viacepService{
		client:  http.DefaultClient,
		baseURL: server.URL,
	}

	result, err := vs.GetLocation(context.Background(), "00000000")

	assert.Error(t, err)
	assert.Equal(t, model.ErrCEPNotFound, err)
	assert.Nil(t, result)
}

func TestViaCEPService_GetLocation_NetworkError(t *testing.T) {
	vs := &viacepService{
		client:  http.DefaultClient,
		baseURL: "http://localhost:99999",
	}

	result, err := vs.GetLocation(context.Background(), "01310100")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to call ViaCEP API")
	assert.Nil(t, result)
}