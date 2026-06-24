package grpcadapter

import (
	"context"
	"fetcher-service-refactor/internal/contextkeys"
	"fetcher-service-refactor/internal/service/outgoingport"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func LoggingAndTraceInterceptor(baseLogger outgoingport.LoggerPort) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		
		// 1. Берем наш базовый логгер и добавляем техническую информацию о gRPC методе
		l := baseLogger.WithFields(outgoingport.Fields{
			"grpc_method": info.FullMethod,
		})

		
		// 2. Пытаемся достать trace_id из метаданных (присланных от parser-service)
		md, ok := metadata.FromIncomingContext(ctx)
		if ok {
			traceIDs := md.Get("x-trace-id")
			if len(traceIDs) > 0 {
				// Если нашли, добавляем его в логгер
				l = l.WithFields(outgoingport.Fields{
					"trace_id": traceIDs[0],
				})
			}

			ctx = contextkeys.ContextWithLogger(ctx, l)
			ctx = contextkeys.ContextWithTraceID(ctx, traceIDs[0])
		}

		// 4. Идем дальше к хендлеру
		return handler(ctx, req)
	}
}