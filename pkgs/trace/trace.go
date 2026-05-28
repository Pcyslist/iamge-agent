package trace

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.34.0"
	oteltrace "go.opentelemetry.io/otel/trace"
)

func init() {
	serviceName := os.Getenv("SERVICE_NAME")
	if serviceName == "" {
		serviceName = "DATAMESH"
	}

	serviceVersion := os.Getenv("SERVICE_VERSION")
	if serviceVersion == "" {
		serviceVersion = "0.1"
	}

	resource, err := newResource(serviceName, serviceVersion)
	if err != nil {
		log.Fatalf("new trace resource: %v", err)
	}

	tracerProvider, err := newTracerProvider(context.Background(), resource)
	if err != nil {
		log.Fatalf("new trace provider: %v", err)
	}
	otel.SetTracerProvider(tracerProvider)

	meterProvider, err := newMeterProvider(context.Background(), resource)
	if err != nil {
		log.Fatalf("new meter provider: %v", err)
	}
	otel.SetMeterProvider(meterProvider)

	otel.SetTextMapPropagator(newPropagator())
}

func newResource(serviceName, serviceVersion string) (*resource.Resource, error) {
	return resource.Merge(resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion(serviceVersion),
		))
}

func newPropagator() propagation.TextMapPropagator {
	return propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	)
}

func newTracerProvider(ctx context.Context, res *resource.Resource) (*trace.TracerProvider, error) {
	tpOptions := []trace.TracerProviderOption{
		trace.WithResource(res),
	}

	if traceEndPoint := os.Getenv("OTEL_EXPORTER_OTLP_TRACES_ENDPOINT"); traceEndPoint != "" {
		var err error
		var traceExporter trace.SpanExporter
		if strings.ToLower(traceEndPoint) == "stdout" {
			traceExporter, err = stdouttrace.New(stdouttrace.WithPrettyPrint())
		} else {
			// 通过设置以下环境变量来指定trace endpoint:
			// OTEL_EXPORTER_OTLP_TRACES_ENDPOINT: https://localhost:4318/v1/traces
			// ref: https://pkg.go.dev/go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp
			traceExporter, err = otlptracehttp.New(ctx)
		}
		if err != nil {
			return nil, fmt.Errorf("new trace exporter: %w", err)
		}
		tpOptions = append(tpOptions, trace.WithBatcher(traceExporter))
	}

	// 可以通过设置以下两个环境变量来设置采样率
	// OTEL_TRACES_SAMPLER: parentbased_traceidratio
	// OTEL_TRACES_SAMPLER_ARG: 0.1
	// ref: https://opentelemetry.io/docs/languages/sdk-configuration/general/#otel_traces_sampler

	return trace.NewTracerProvider(tpOptions...), nil
}

func newMeterProvider(ctx context.Context, res *resource.Resource) (*metric.MeterProvider, error) {
	mpOptions := []metric.Option{
		metric.WithResource(res),
	}

	if metricEndPoint := os.Getenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT"); metricEndPoint != "" {
		// 通过设置环境变量来指定metrics endpoint:
		// OTEL_EXPORTER_OTLP_METRICS_ENDPOINT: https://localhost:4318/v1/metrics
		// ref: https://pkg.go.dev/go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp

		meterExporter, err := otlpmetrichttp.New(ctx)
		if err != nil {
			return nil, fmt.Errorf("new meter provider: %w", err)
		}
		mpOptions = append(mpOptions, metric.WithReader(metric.NewPeriodicReader(meterExporter)))
	}

	return metric.NewMeterProvider(mpOptions...), nil
}

func Start(ctx context.Context, scopeName, spanName string, opts ...oteltrace.SpanStartOption) (context.Context, oteltrace.Span) {
	return otel.GetTracerProvider().Tracer(scopeName).Start(ctx, spanName, opts...)
}

func GetTraceID(ctx context.Context) string {
	// 从 context 中提取当前的 Span
	span := oteltrace.SpanFromContext(ctx)
	// 获取 Span 的上下文信息
	spanCtx := span.SpanContext()

	// 检查 Span 是否有效（防止空 Span 导致的问题）
	if spanCtx.IsValid() {
		return spanCtx.TraceID().String()
	}
	return ""
}
