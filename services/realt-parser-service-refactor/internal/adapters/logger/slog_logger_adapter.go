package logger

import (
	"context"
	"io"
	"log/slog"
	"os"

	"realt-parser-service-refactor/internal/service/outgoingport"

	"github.com/lmittmann/tint"
)

type SlogAdapter struct {
	logger *slog.Logger
}

type SlogConfig struct {
	Writer    io.Writer
	Level     slog.Leveler
	AddSource bool
	IsJSON    bool
	UseColor  bool
}

func NewSlogAdapter(cfg SlogConfig) *SlogAdapter {
	if cfg.Writer == nil {
		cfg.Writer = os.Stdout
	}
	if cfg.Level == nil {
		cfg.Level = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{
		AddSource: cfg.AddSource,
		Level:     cfg.Level,
	}

	var handler slog.Handler
	if cfg.IsJSON {
		handler = slog.NewJSONHandler(cfg.Writer, opts)
	} else if cfg.UseColor {

		tintOpts := &tint.Options{
			Level:      cfg.Level,
			AddSource:  cfg.AddSource,
			TimeFormat: "2006-01-02 15:04:05",
		}

		handler = tint.NewHandler(cfg.Writer, tintOpts)
	} else {
		handler = slog.NewTextHandler(cfg.Writer, opts)
	}

	logger := slog.New(handler)
	return &SlogAdapter{logger: logger}
}

// fieldsToSlogAttrs конвертирует port.Fields в []slog.Attr
func (a *SlogAdapter) fieldsToSlogAttrs(fields outgoingport.Fields) []slog.Attr {
	attrs := make([]slog.Attr, 0, len(fields))
	for k, v := range fields {
		attrs = append(attrs, slog.Any(k, v))
	}
	return attrs
}

func (a *SlogAdapter) Info(ctx context.Context, msg string, fields outgoingport.Fields) {
	a.logger.LogAttrs(ctx, slog.LevelInfo, msg, a.fieldsToSlogAttrs(fields)...)
}

func (a *SlogAdapter) Warn(ctx context.Context, msg string, fields outgoingport.Fields) {
	a.logger.LogAttrs(ctx, slog.LevelWarn, msg, a.fieldsToSlogAttrs(fields)...)
}

func (a *SlogAdapter) Error(ctx context.Context, msg string, err error, fields outgoingport.Fields) {
	attrs := a.fieldsToSlogAttrs(fields)
	if err != nil {
		attrs = append(attrs, slog.String("error", err.Error()))
	}
	a.logger.LogAttrs(ctx, slog.LevelError, msg, attrs...)
}

func (a *SlogAdapter) Debug(ctx context.Context,msg string, fields outgoingport.Fields) {
	a.logger.LogAttrs(ctx, slog.LevelDebug, msg, a.fieldsToSlogAttrs(fields)...)
}

func (a *SlogAdapter) WithFields(fields outgoingport.Fields) outgoingport.LoggerPort {
	attrs := a.fieldsToSlogAttrs(fields)
	
	args := make([]any, len(attrs))
	for i, v := range attrs {
		args[i] = v
	}
	
	return &SlogAdapter{logger: a.logger.With(args...)}
}
