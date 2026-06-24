package storageclient

import (
	"context"
	"fmt"
	"real-estate-system/pkg/storage_grpc"
	"time"

	"favorites-service-refactor/internal/contextkeys"
	"favorites-service-refactor/internal/domain/entity"
	"favorites-service-refactor/internal/service/outgoingport"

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

func NewStorageClientAdapter(conn grpc.ClientConnInterface) *StorageClientAdapter {
	return &StorageClientAdapter{
		client: storage_grpc.NewStorageServiceClient(conn),
	}
}

func (c *StorageClientAdapter) GetObjectsByMasterIDs(ctx context.Context, masterIDs []uuid.UUID) ([]entity.ListingCard, error) {

	if len(masterIDs) == 0 {
		return nil, nil
	}

	traceID := contextkeys.TraceIDFromContext(ctx)

	getCtx, cancel := context.WithTimeout(ctx, storageTimeout)
	defer cancel()

	md := metadata.Pairs("x-trace-id", traceID)
	getCtx = metadata.NewOutgoingContext(getCtx, md)

	var ids []string
	for _, id := range masterIDs {
		ids = append(ids, id.String())
	}

	grpcReq := &storage_grpc.GetByIDsRequest{
		MasterIds: ids,
	}

	grpcResp, err := c.client.GetListingsByIDs(getCtx, grpcReq)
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

	listings := make([]entity.ListingCard, 0, len(grpcResp.Items))
	for _, lst := range grpcResp.Items {
		id, err := uuid.Parse(lst.MasterId)
		if err != nil {
			return nil, fmt.Errorf("failed to parse UUID: %w", err) 
		}
		parsedAt, err := time.Parse(time.RFC3339, lst.ParsedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to parse time: %w", err)
		}
		listings = append(listings, entity.ListingCard{
			MasterID: id,
			DuplicatesCount: int(lst.DuplicatesCount),
			PriceUSD: lst.PriceUsd,
			PriceBYN: lst.PriceByn,
			PriceType: lst.PriceType,
			Images: lst.Images,
			Address: lst.Address,
			Title: lst.Title,
			ParsedAt: parsedAt,
			Status: lst.Status,
		})
	}

	return listings, nil
}
