package grpcadapter

import (
	"context"
	"fmt"
	"net"
	"real-estate-system/pkg/storage_grpc"
	"storage-service-refactor/internal/service/outgoingport"

	"google.golang.org/grpc"
)

type GrpcServer struct {
	server   *grpc.Server
	listener net.Listener
	logger   outgoingport.LoggerPort
}

func NewGrpcServer(port string, handler *GetListingsHandler, baseLogger outgoingport.LoggerPort) (*GrpcServer, error) {
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(LoggingAndTraceInterceptor(baseLogger)),
	)
	storage_grpc.RegisterStorageServiceServer(grpcServer, handler)

	listener, err := net.Listen("tcp", ":"+port) // Стандартный порт для gRPC
	if err != nil {
		return nil, fmt.Errorf("failed to listen on port %s: %w", port, err)
	}
	baseLogger.Info(context.Background(), "gRPC server listening", outgoingport.Fields{
		"port": port,
	})

	return &GrpcServer{
		server:   grpcServer,
		listener: listener,
		logger:   baseLogger,
	}, nil
}

// Start запускает HTTP-сервер
func (s *GrpcServer) Start() error {
	// ListenAndServe будет работать, пока не получит ошибку или команду Shutdown
	if err := s.server.Serve(s.listener); err != nil {
		s.logger.Error(context.Background(), "Could not start gRPC server", err, nil)
		return fmt.Errorf("could not start gRPC server: %w", err)
	}
	return nil
}

// Stop корректно останавливает сервер
func (s *GrpcServer) Stop(ctx context.Context) error {
	s.logger.Info(ctx, "Initiating gRPC server graceful shutdown...", nil)

	// Создаем канал, чтобы узнать, когда сервер реально остановится
	stopped := make(chan struct{})
	go func() {
		s.server.GracefulStop() // Блокирующий вызов
		close(stopped)
	}()

	// Ждем: либо сервер остановится сам, либо истечет время (Context)
	select {
	case <-stopped:
		s.logger.Info(ctx, "gRPC server stopped gracefully", nil)
		return nil
	case <-ctx.Done():
		s.logger.Warn(ctx, "Graceful shutdown timed out, forcing stop", nil)
		s.server.Stop() // Жестко рубим оставшиеся соединения
		return fmt.Errorf("forced shutdown due to context cancellation: %w", ctx.Err())
	}
}
