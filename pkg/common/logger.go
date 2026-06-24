package common

import "context"

type Logger interface {
	Debug(ctx context.Context, msg string, keysAndValues ...interface{})
	Info(ctx context.Context, msg string, keysAndValues ...interface{})
	Warn(ctx context.Context, msg string, keysAndValues ...interface{})
	Error(ctx context.Context, err error, msg string, keysAndValues ...interface{})
}

type noopLogger struct{}

func (l *noopLogger) Debug(ctx context.Context, msg string, keysAndValues ...interface{})            {}
func (l *noopLogger) Info(ctx context.Context, msg string, keysAndValues ...interface{})             {}
func (l *noopLogger) Warn(ctx context.Context, msg string, keysAndValues ...interface{})             {}
func (l *noopLogger) Error(ctx context.Context, err error, msg string, keysAndValues ...interface{}) {}

func NewNoopLogger() Logger {
	return &noopLogger{}
}