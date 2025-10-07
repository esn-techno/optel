package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/esn-techno/optel/servico-b/internal/handler"
	"github.com/esn-techno/optel/servico-b/internal/otel"
)

func main() {
	ctx := context.Background()
	zipkin := os.Getenv("ZIPKIN_ENDPOINT")
	tp, err := otel.InitTracerProvider("service-b", zipkin)
	if err != nil {
		log.Fatalf("init tracer: %v", err)
	}
	defer func() { _ = tp.Shutdown(ctx) }()

	weatherKey := os.Getenv("WEATHER_API_KEY")
	if weatherKey == "" {
		log.Fatalf("WEATHER_API_KEY is required")
	}

	h := handler.NewCepHandler(weatherKey)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/zipcode", otelhttp.NewHandler(http.HandlerFunc(h.CepHandler), "CepHandler").ServeHTTP)

	addr := ":8081"
	log.Printf("service-b listening %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("http server: %v", err)
	}
}
