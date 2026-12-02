package observability

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
	"go.uber.org/zap"
)

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// Cambia los ids numéricos por {id}
func normalizePath(path string) string {
	parts := strings.Split(path, "/")
	for i, p := range parts {
		if p != "" && strings.Trim(p, "0123456789") == "" {
			parts[i] = "{id}"
		}
	}
	out := strings.Join(parts, "/")
	if out == "" {
		return "/"
	}
	return out
}

// Abre el span, ejecuta el handler y registra la métrica y el log
func (o *Obs) HTTPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" || r.URL.Path == "/heartbeat" {
			next.ServeHTTP(w, r)
			return
		}

		route := normalizePath(r.URL.Path)
		start := time.Now()

		var opts []opentracing.StartSpanOption
		if wireCtx, err := o.Tracer.Extract(opentracing.HTTPHeaders, opentracing.HTTPHeadersCarrier(r.Header)); err == nil {
			opts = append(opts, opentracing.ChildOf(wireCtx))
		}
		span := o.Tracer.StartSpan(r.Method+" "+route, opts...)
		ext.SpanKindRPCServer.Set(span)
		ext.Component.Set(span, "http")
		ext.HTTPMethod.Set(span, r.Method)
		ext.HTTPUrl.Set(span, r.URL.Path)

		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r.WithContext(opentracing.ContextWithSpan(r.Context(), span)))
		elapsed := time.Since(start)

		ext.HTTPStatusCode.Set(span, uint16(sw.status))
		if sw.status >= 500 {
			ext.Error.Set(span, true)
		}
		tid := traceID(span)
		span.Finish()

		o.Scope.Tagged(map[string]string{
			"method": r.Method, "route": route, "status": strconv.Itoa(sw.status),
		}).Counter("http_requests_total").Inc(1)
		o.Scope.Tagged(map[string]string{
			"method": r.Method, "route": route,
		}).Timer("http_request_duration").Record(elapsed)

		o.Logger.Info("petición http",
			zap.String("method", r.Method),
			zap.String("route", route),
			zap.Int("status", sw.status),
			zap.Float64("duration_ms", float64(elapsed.Microseconds())/1000),
			zap.String("trace_id", tid),
		)
	})
}
