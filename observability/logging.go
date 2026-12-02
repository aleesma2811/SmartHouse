package observability

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func newLogger(service string) *zap.Logger {
	cfg := zap.NewProductionConfig() // Muestra los logs en JSON
	cfg.EncoderConfig.TimeKey = "ts"
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder // Hora legible
	cfg.Sampling = nil                                        // Mostrar todos los logs
	l, err := cfg.Build()
	if err != nil {
		l = zap.NewNop()
	}
	host, _ := os.Hostname()
	return l.With( // Agregar a los logs nombre del servicio y del pod
		zap.String("service", service),
		zap.String("instance", envOr("INSTANCE_ID", host)),
	)
}
