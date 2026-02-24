package logger

import (
	"fiberExample/config"
	"log/slog"
	"os"
	"time"
)

type ILogger interface {
	Info(msg string, args ...any)
	Error(msg string, err error, args ...any)
}

type Logger struct {
}

func (l Logger) Info(msg string, args ...any) {
	slog.Info(msg, args...)
}

func (l Logger) Error(msg string, err error, args ...any) {
	args = append(args, "err", err)
	slog.Error(msg, args...)
}

func NewLogger(cfg *config.Config) *Logger {
	opts := &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				a.Key = "ts"
				a.Value = slog.StringValue(a.Value.Time().UTC().Format(time.RFC3339Nano))
			}
			return a
		},
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	logger.With(slog.String("app", cfg.App.Name))

	slog.SetDefault(logger)

	return &Logger{}
}
