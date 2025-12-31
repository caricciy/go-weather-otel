package data

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/caricciy/weather/internal/entity"
	"go.opentelemetry.io/otel"
)

// ViaCEP API specific DTO
type cepDTO struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Unidade     string `json:"unidade"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade,omitempty"`
	UF          string `json:"uf"`
	Estado      string `json:"estado"`
	Regiao      string `json:"regiao"`
	Ibge        string `json:"ibge"`
	Gia         string `json:"gia"`
	Ddd         string `json:"ddd"`
	Siafi       string `json:"siafi"`
	Erro        bool   `json:"erro,omitempty"`
}

type ViaCEPStore struct {
	targetEndpoint string
}

func NewViaCEPStore() *ViaCEPStore {
	return &ViaCEPStore{
		targetEndpoint: "https://viacep.com.br/ws/%s/json",
	}
}

// GetCEP implements entity.CEPRepository
func (s *ViaCEPStore) GetCEP(ctx context.Context, cep string) (*entity.CEP, error) {
	ctx, span := otel.GetTracerProvider().Tracer("weather").Start(ctx, "weather-zipcode-query")
	defer span.End()

	// Create request with context
	req, err := http.NewRequestWithContext(
		ctx,
		"GET",
		fmt.Sprintf(s.targetEndpoint, cep),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Executar request
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}

	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(resp.Body)

	// Validar status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch CEP: received status code %d", resp.StatusCode)
	}

	// Decodificar DTO
	var cepData cepDTO
	if err := json.NewDecoder(resp.Body).Decode(&cepData); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Verificar se CEP foi encontrado
	if cepData.Erro {
		return nil, fmt.Errorf("cep not found")
	}

	// Convert DTO to domain entity
	return &entity.CEP{
		CEP:        cepData.Cep,
		Localidade: cepData.Localidade,
		UF:         cepData.UF,
	}, nil
}
