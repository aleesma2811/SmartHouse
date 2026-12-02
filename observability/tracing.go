package observability

import (
	"strings"

	"github.com/opentracing/opentracing-go"
	jaeger "github.com/uber/jaeger-client-go"
	jaegercfg "github.com/uber/jaeger-client-go/config"
	"google.golang.org/grpc/metadata"
)

// Registra todas las peticiones
func newTracer(service, endpoint string) (opentracing.Tracer, func(), error) {
	cfg := jaegercfg.Configuration{
		ServiceName: service,
		Sampler:     &jaegercfg.SamplerConfig{Type: jaeger.SamplerTypeConst, Param: 1},
		Reporter:    &jaegercfg.ReporterConfig{CollectorEndpoint: endpoint},
	}
	tracer, closer, err := cfg.NewTracer()
	if err != nil {
		return nil, nil, err
	}
	return tracer, func() { _ = closer.Close() }, nil
}

// Obtiene el ID del trace de un span
func traceID(span opentracing.Span) string {
	if sc, ok := span.Context().(jaeger.SpanContext); ok {
		return sc.TraceID().String()
	}
	return ""
}

// Adapta los metadatos de gRPC para que OpenTracing pueda escribir y leer el contexto de la traza
type mdCarrier metadata.MD

func (c mdCarrier) Set(key, val string) {
	c[strings.ToLower(key)] = []string{val}
}

func (c mdCarrier) ForeachKey(handler func(key, val string) error) error {
	for k, vs := range c {
		for _, v := range vs {
			if err := handler(k, v); err != nil {
				return err
			}
		}
	}
	return nil
}
