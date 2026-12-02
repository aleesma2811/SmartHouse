package observability

import (
	"net/http"
	"time"

	"github.com/uber-go/tally/v4"
	tprom "github.com/uber-go/tally/v4/prometheus"
)

func newMetrics(service string) (tally.Scope, http.Handler, func()) {
	reporter := tprom.NewReporter(tprom.Options{})
	scope, closer := tally.NewRootScope(tally.ScopeOptions{
		Prefix:          "smarthouse",
		Tags:            map[string]string{"service": service}, // Tag = nombre de cada servicio
		CachedReporter:  reporter,
		Separator:       tprom.DefaultSeparator,
		SanitizeOptions: &tprom.DefaultSanitizerOpts,
	}, time.Second)
	return scope, reporter.HTTPHandler(), func() { _ = closer.Close() }
}
