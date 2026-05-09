package model

import "encoding/json"

type CEPRequest struct {
	CEP string `json:"cep"`
}

type TemperatureResponse struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type ViaCEPResponse struct {
	Cep         string            `json:"cep"`
	Logradouro  string            `json:"logradouro"`
	Complemento string            `json:"complemento"`
	Unidade     string            `json:"unidade"`
	Bairro      string            `json:"bairro"`
	Localidade  string            `json:"localidade"`
	Uf          string            `json:"uf"`
	Estado      string            `json:"estado"`
	Regiao      string            `json:"regiao"`
	Ibge        string            `json:"ibge"`
	Gia         string            `json:"gia"`
	Ddd         string            `json:"ddd"`
	Siafi       string            `json:"siafi"`
	Erro        json.RawMessage   `json:"erro"`
	HasErro     bool              `json:"-"`
}

// UnmarshalJSON implements custom unmarshaling to handle the "erro" field
// which can be either a boolean or a string in the ViaCEP API response.
func (v *ViaCEPResponse) UnmarshalJSON(data []byte) error {
	type Alias ViaCEPResponse

	aux := &struct {
		Erro interface{} `json:"erro"`
		*Alias
	}{
		Alias: (*Alias)(v),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	switch raw := aux.Erro.(type) {
	case bool:
		v.HasErro = raw
	case string:
		v.HasErro = raw != ""
	case nil:
		v.HasErro = false
	}

	// Store raw erro value for debugging purposes, but we use HasErro for logic
	if aux.Erro != nil {
		v.Erro, _ = json.Marshal(aux.Erro)
	}

	return nil
}