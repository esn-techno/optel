package otel

import (
	"context"
	"log"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
)

var tp *sdktrace.TracerProvider

// Init inicializa o OpenTelemetry e retorna uma função de shutdown
func Init(ctx context.Context, serviceName string) func(context.Context) error {
	zipkinURL := os.Getenv("ZIPKIN_URL")
	if zipkinURL == "" {
		zipkinURL = "http://otel-collector:4318/v1/traces"
	}

	// Exportador OTLP/HTTP → OTEL Collector
	exp, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint(zipkinURL),
		otlptracehttp.WithInsecure(),
	)
	if err != nil {
		log.Fatalf("falha ao criar exportador OTLP: %v", err)
	}

	// Provider com recurso (service name)
	tp = sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(serviceName),
		)),
	)

	// Define provider global
	otel.SetTracerProvider(tp)

	log.Printf("OpenTelemetry inicializado para %s, exportando para %s", serviceName, zipkinURL)

	return tp.Shutdown
}
