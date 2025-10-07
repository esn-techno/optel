package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

var ErrNotFound = errors.New("not found")

var ErrIvalidCEP = errors.New("invalid zipcode")

type viaCEPResp struct {
	CEP        string `json:"cep"`
	Logradouro string `json:"logradouro"`
	Bairro     string `json:"bairro"`
	Localidade string `json:"localidade"`
	Uf         string `json:"uf"`
	Erro       string `json:"erro,omitempty"`
}

func LookupAddress(ctx context.Context, cep string) (city, state string, err error) {
	client := &http.Client{Timeout: 10 * time.Second, Transport: otelhttp.NewTransport(http.DefaultTransport)}
	url := fmt.Sprintf("https://viacep.com.br/ws/%s/json/", cep)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	resp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", ErrNotFound
	}

	var out viaCEPResp
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", "", ErrIvalidCEP
	}
	if out.Erro != "" || out.Localidade == "" {
		return "", "", ErrNotFound
	}

	return out.Localidade, out.Uf, nil
}
