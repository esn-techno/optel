package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"

	"github.com/esn-techno/optel/servico-b/internal/service"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

var cepRe = regexp.MustCompile(`^[0-9]{8}$`)

type CepHandler struct {
	tracer     trace.Tracer
	weatherKey string
}

func NewCepHandler(weatherKey string) *CepHandler {
	return &CepHandler{tracer: otel.Tracer("service-b/handler"), weatherKey: weatherKey}
}

type CepRequest struct {
	Cep string `json:"cep"`
}

type CepResponse struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

func (h *CepHandler) validateCEP(cep string) error {
	if cep == "" {
		return errors.New("invalid zipcode")
	}
	if !cepRe.MatchString(cep) {
		return errors.New("invalid zipcode")
	}
	return nil
}

func (h *CepHandler) CepHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, root := h.tracer.Start(ctx, "CepHandler")
	defer root.End()

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req CepRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "invalid zipcode"})
		return
	}

	if err := h.validateCEP(req.Cep); err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": "invalid zipcode"})
		return
	}

	// 1) ViaCEP
	ctx1, span1 := h.tracer.Start(ctx, "viacep.lookup")
	city, state, err := service.LookupAddress(ctx1, req.Cep)
	span1.End()
	if err != nil {
		if err == service.ErrNotFound {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]string{"message": "can not find zipcode"})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": err.Error()})
		return
	}

	// 2) WeatherAPI
	ctx2, span2 := h.tracer.Start(ctx, "weather.lookup")
	tempC, err := service.GetCurrentTemperature(ctx2, city, state, h.weatherKey)
	span2.End()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": err.Error()})
		return
	}

	resp := CepResponse{
		City:  fmt.Sprintf("%s - %s", city, state),
		TempC: round(tempC, 2),
		TempF: round(cToF(tempC), 2),
		TempK: round(cToK(tempC), 2),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

func cToF(c float64) float64 { return c*9.0/5.0 + 32.0 }
func cToK(c float64) float64 { return c + 273.15 }
func round(v float64, prec int) float64 {
	p := 1.0
	for i := 0; i < prec; i++ {
		p *= 10
	}
	return float64(int(v*p+0.5)) / p
}
