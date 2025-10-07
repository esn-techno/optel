package otel

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/zipkin"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.20.0"
)

func InitTracerProvider(serviceName, zipkinEndpoint string) (*tracesdk.TracerProvider, error) {
	if zipkinEndpoint == "" {
		zipkinEndpoint = "http://zipkin:9411/api/v2/spans"
	}
	exp, err := zipkin.New(zipkinEndpoint)
	if err != nil {
		return nil, fmt.Errorf("creating zipkin exporter: %w", err)
	}

	res, err := resource.New(context.Background(),
		resource.WithAttributes(semconv.ServiceNameKey.String(serviceName)),
	)
	if err != nil {
		return nil, fmt.Errorf("creating resource: %w", err)
	}

	tp := tracesdk.NewTracerProvider(
		tracesdk.WithBatcher(exp),
		tracesdk.WithSampler(tracesdk.AlwaysSample()),
		tracesdk.WithResource(res),
	)
	otel.SetTracerProvider(tp)
	// Definir propagator (W3C TraceContext)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	return tp, nil
}
