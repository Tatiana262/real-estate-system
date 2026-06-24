package storageclient

import (
	"context"
	"fmt"
	"real-estate-system/pkg/storage_grpc"
	"time"

	"actualization-service-refactor/internal/contextkeys"
	"actualization-service-refactor/internal/domain/valueobject"
	"actualization-service-refactor/internal/service/outgoingport"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const storageTimeout = 10 * time.Second

type StorageClientAdapter struct {
	client storage_grpc.StorageServiceClient
}

const (
	statusActive   = "active"
	statusArchived = "archived"
)

func NewStorageClientAdapter(conn grpc.ClientConnInterface) *StorageClientAdapter {
	return &StorageClientAdapter{
		client: storage_grpc.NewStorageServiceClient(conn),
	}
}

func (c *StorageClientAdapter) GetObjectsForActualization(ctx context.Context, strategy valueobject.Strategy,
	target valueobject.Target, limit int,
) ([]valueobject.StorageObject, error) {
	traceID := contextkeys.TraceIDFromContext(ctx)

	getCtx, cancel := context.WithTimeout(ctx, storageTimeout)
	defer cancel() // Обязательно, чтобы не было утечек

	md := metadata.Pairs("x-trace-id", traceID)
	getCtx = metadata.NewOutgoingContext(getCtx, md)

	var st string
	switch strategy {
	case valueobject.StrategyActualizeActive:
		st = statusActive
	case valueobject.StrategyActualizeArch:
		st = statusArchived
	}
	grpcReq := &storage_grpc.GetListingsRequest{
		Limit:    int32(limit),
		Status:   st,
		Category: target.Category(),
		Location: target.Location(),
		Source:   target.Source(),
	}

	grpcResp, err := c.client.GetOldestListings(getCtx, grpcReq)
	if err != nil {
		// logger.Error(ctx, "Storage service call failed", err, nil)

		// Анализируем код ошибки gRPC
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				return nil, fmt.Errorf("%w: %v", outgoingport.ErrDataUnprocessable, err)
			}
		}

		// временный сбой инфраструктуры
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrStorageInfrastructureFailure, err)
	}

	storageObjects := make([]valueobject.StorageObject, 0, len(grpcResp.Items))
	for _, item := range grpcResp.Items {
		obj, err := valueobject.NewStorageObject(item.SourceId, item.AdLink, item.Source)
		if err != nil {
			return nil, err
		}
		storageObjects = append(storageObjects, obj)

	}

	return storageObjects, nil
}


func (c *StorageClientAdapter) GetObjectsById(ctx context.Context, id uuid.UUID) ([]valueobject.StorageObject, error) {
	traceID := contextkeys.TraceIDFromContext(ctx)

	getCtx, cancel := context.WithTimeout(ctx, storageTimeout)
	defer cancel() // Обязательно, чтобы не было утечек

	md := metadata.Pairs("x-trace-id", traceID)
	getCtx = metadata.NewOutgoingContext(getCtx, md)


	grpcReq := &storage_grpc.ClusterRequest{
		MasterId: id.String(),
	}

	grpcResp, err := c.client.GetClusterListings(getCtx, grpcReq)
	if err != nil {
		// logger.Error(ctx, "Storage service call failed", err, nil)

		// Анализируем код ошибки gRPC
		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.InvalidArgument:
				return nil, fmt.Errorf("%w: %v", outgoingport.ErrDataUnprocessable, err)
			}
		}

		// временный сбой инфраструктуры
		return nil, fmt.Errorf("%w: %v", outgoingport.ErrStorageInfrastructureFailure, err)
	}

	storageObjects := make([]valueobject.StorageObject, 0, len(grpcResp.Items))
	for _, item := range grpcResp.Items {
		obj, err := valueobject.NewStorageObject(item.SourceId, item.AdLink, item.Source)
		if err != nil {
			return nil, err
		}
		storageObjects = append(storageObjects, obj)

	}

	return storageObjects, nil
}