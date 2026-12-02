package observability

import (
	"net/http"
	"os"

	"github.com/opentracing/opentracing-go"
	"github.com/uber-go/tally/v4"
	"go.uber.org/zap"
)

type Obs struct {
	service string
	Logger  *zap.Logger
	Scope   tally.Scope
	Tracer  opentracing.Tracer
	metrics http.Handler
}

func Init(service string) (*Obs, func()) {
	logger := newLogger(service)
	restoreStdLog := zap.RedirectStdLog(logger)

	scope, metricsHandler, closeMetrics := newMetrics(service)

	tracer, closeTracer, err := newTracer(service, envOr("JAEGER_ENDPOINT", "http://jaeger:14268/api/traces"))
	if err != nil {
		logger.Warn("trazas desactivadas", zap.Error(err))
		tracer = opentracing.NoopTracer{}
		closeTracer = func() {}
	}
	opentracing.SetGlobalTracer(tracer)

	o := &Obs{
		service: service,
		Logger:  logger,
		Scope:   scope,
		Tracer:  tracer,
		metrics: metricsHandler,
	}
	logger.Info("observabilidad lista", zap.String("jaeger", envOr("JAEGER_ENDPOINT", "http://jaeger:14268/api/traces")))

	shutdown := func() {
		closeTracer()
		closeMetrics()
		restoreStdLog()
		_ = logger.Sync()
	}
	return o, shutdown
}

func (o *Obs) MetricsHandler() http.Handler { return o.metrics }

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
