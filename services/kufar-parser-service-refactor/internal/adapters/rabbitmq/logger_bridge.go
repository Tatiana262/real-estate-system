package rabbitmq

import (
	"context"
	"real-estate-system/pkg/common"

	"kufar-parser-service-refactor/internal/service/outgoingport"
)

type PkgLoggerBridge struct {
	internalLogger outgoingport.LoggerPort
}

func NewPkgLoggerBridge(logger outgoingport.LoggerPort) common.Logger {
	return &PkgLoggerBridge{internalLogger: logger}
}

func (b *PkgLoggerBridge) toFields(keysAndValues ...any) outgoingport.Fields {
	if len(keysAndValues) == 1 {
		if f, ok := keysAndValues[0].(map[string]any); ok {
			return outgoingport.Fields(f)
		}
	}

	fields := make(outgoingport.Fields, len(keysAndValues)/2)
	for i := 0; i < len(keysAndValues); i += 2 {
		key, ok := keysAndValues[i].(string)
		if !ok || i+1 >= len(keysAndValues) {
			continue
		}
		fields[key] = keysAndValues[i+1]
	}
	return fields
}

func (b *PkgLoggerBridge) Debug(ctx context.Context, msg string, keysAndValues ...interface{}) {
	b.internalLogger.Debug(ctx, msg, b.toFields(keysAndValues...))
}

func (b *PkgLoggerBridge) Info(ctx context.Context, msg string, keysAndValues ...interface{}) {
	b.internalLogger.Info(ctx, msg, b.toFields(keysAndValues...))
}

func (b *PkgLoggerBridge) Warn(ctx context.Context, msg string, keysAndValues ...interface{}) {
	b.internalLogger.Warn(ctx, msg, b.toFields(keysAndValues...))
}

func (b *PkgLoggerBridge) Error(ctx context.Context, err error, msg string, keysAndValues ...interface{}) {
	b.internalLogger.Error(ctx, msg, err, b.toFields(keysAndValues...))
}
