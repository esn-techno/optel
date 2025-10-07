package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

var cepRe = regexp.MustCompile(`^[0-9]{8}$`)

type Handler struct {
	serviceBURL string
	tracer      trace.Tracer
	client      *http.Client
}

func NewHandler(serviceBURL string) *Handler {
	return &Handler{
		serviceBURL: serviceBURL,
		tracer:      otel.Tracer("service-a/handler"),
		client: &http.Client{
			Timeout:   10 * time.Second,
			Transport: otelhttp.NewTransport(http.DefaultTransport),
		},
	}
}

type CepRequest struct {
	Cep string `json:"cep"`
}

func (h *Handler) validateCEP(cep string) error {
	if cep == "" {
		return errors.New("invalid zipcode")
	}
	if !cepRe.MatchString(cep) {
		return errors.New("invalid zipcode")
	}
	return nil
}

func (h *Handler) CepHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	_, span := h.tracer.Start(ctx, "CepHandler")
	defer span.End()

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

	// chama service-b — cria span específico para medir a chamada
	ctxCall, callSpan := h.tracer.Start(ctx, "call-service-b")
	defer callSpan.End()

	b, _ := json.Marshal(req)
	hreq, err := http.NewRequestWithContext(ctxCall, http.MethodPost, h.serviceBURL, bytes.NewReader(b))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	hreq.Header.Set("Content-Type", "application/json")

	resp, err := h.client.Do(hreq)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": err.Error()})
		return
	}
	defer resp.Body.Close()

	// Replicar resposta de service-b
	w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}
