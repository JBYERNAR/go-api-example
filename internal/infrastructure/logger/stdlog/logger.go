package stdlog

import (
	"log/slog"
	"os"

	"github.com/JBYERNAR/go-clean-architecture-example/internal/logger"
)

type adapter struct {
	logger *slog.Logger
}

func New() logger.Logger {
	handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})

	return &adapter{
		logger: slog.New(handler),
	}
}

func (a *adapter) Debug(msg string, fields ...any) {
	a.logger.Debug(msg, fields...)
}

func (a *adapter) Info(msg string, fields ...any) {
	a.logger.Info(msg, fields...)
}

func (a *adapter) Warn(msg string, fields ...any) {
	a.logger.Warn(msg, fields...)
}

func (a *adapter) Error(msg string, fields ...any) {
	a.logger.Error(msg, fields...)
}

func (a *adapter) With(fields ...any) logger.Logger {
	return &adapter{
		logger: a.logger.With(fields...),
	}
}
