package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/esn-techno/optel/servico-a/internal/handler"
	"github.com/esn-techno/optel/servico-a/internal/otel"
)

func main() {
	ctx := context.Background()
	zipkin := os.Getenv("ZIPKIN_ENDPOINT")
	tp, err := otel.InitTracerProvider("service-a", zipkin)
	if err != nil {
		log.Fatalf("init tracer: %v", err)
	}
	defer func() { _ = tp.Shutdown(ctx) }()

	serviceB := os.Getenv("SERVICE_B_URL")
	if serviceB == "" {
		serviceB = "http://service-b:8081/zipcode"
	}

	h := handler.NewHandler(serviceB)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/zipcode", otelhttp.NewHandler(http.HandlerFunc(h.CepHandler), "CepHandler").ServeHTTP)

	addr := ":8080"
	log.Printf("service-a listening %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("http server: %v", err)
	}
}
