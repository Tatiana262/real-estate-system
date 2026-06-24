package contextkeys

import (
	"context"
	"realt-parser-service-refactor/internal/service/outgoingport"
)

type loggerKeyType struct{}

var loggerKey = loggerKeyType{}

func ContextWithLogger(ctx context.Context, logger outgoingport.LoggerPort) context.Context {
	return context.WithValue(ctx, loggerKey, logger)
}

func LoggerFromContext(ctx context.Context) outgoingport.LoggerPort {
	if logger, ok := ctx.Value(loggerKey).(outgoingport.LoggerPort); ok {
		return logger
	}

	return &noopLogger{}
}

type noopLogger struct{}

func (n *noopLogger) Info(ctx context.Context, msg string, fields outgoingport.Fields)             {}
func (n *noopLogger) Warn(ctx context.Context, msg string, fields outgoingport.Fields)             {}
func (n *noopLogger) Error(ctx context.Context, msg string, err error, fields outgoingport.Fields) {}
func (n *noopLogger) Debug(ctx context.Context, msg string, fields outgoingport.Fields)            {}
func (n *noopLogger) WithFields(fields outgoingport.Fields) outgoingport.LoggerPort                { return n }