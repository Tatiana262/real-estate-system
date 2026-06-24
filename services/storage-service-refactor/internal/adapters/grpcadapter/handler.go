package grpcadapter

import (
	"context"
	"real-estate-system/pkg/storage_grpc"
	"time"

	"storage-service-refactor/internal/adapters/incomingport"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetListingsHandler struct {
	storage_grpc.UnimplementedStorageServiceServer
	serviceActualize incomingport.ActualizationProcessor
	serviceByIds incomingport.ListingsByMasterIdsProcessor
}

func NewGetListingsHandler(serviceActualize incomingport.ActualizationProcessor,
	serviceByIds incomingport.ListingsByMasterIdsProcessor) *GetListingsHandler {
	return &GetListingsHandler{
		serviceActualize: serviceActualize,
		serviceByIds: serviceByIds,
	}
}

func (h *GetListingsHandler) GetOldestListings(ctx context.Context, req *storage_grpc.GetListingsRequest) (*storage_grpc.ListingsResponse, error) {
	if req.Limit <= 0 {
		return nil, status.Error(codes.InvalidArgument, "limit must be positive")
	}

	listings, err := h.serviceActualize.GetOldest(ctx, req.Status, int(req.Limit), req.Category, req.Location, req.Source)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get listings: %v", err)
	}

	return mapToGrpcActualizationResponse(listings), nil
}

func (h *GetListingsHandler) GetClusterListings(ctx context.Context, req *storage_grpc.ClusterRequest) (*storage_grpc.ListingsResponse, error) {
	masterID, err := uuid.Parse(req.MasterId)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid master_id format: %v", err)
	}

	listings, err := h.serviceActualize.GetClusterLinks(ctx, masterID)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get cluster links: %v", err)
	}

	return mapToGrpcActualizationResponse(listings), nil
}


func (h *GetListingsHandler) GetListingsByIDs(ctx context.Context, req *storage_grpc.GetByIDsRequest) (*storage_grpc.SearchItemsResponse, error) {
	if len(req.MasterIds) == 0 {
		return &storage_grpc.SearchItemsResponse{Items: []*storage_grpc.SearchItem{}}, nil
	}

	var ids []uuid.UUID
	for _, idStr := range req.MasterIds {
		id, err := uuid.Parse(idStr)
		if err != nil {
			return nil, status.Errorf(codes.InvalidArgument, "invalid id format: %v", err)
		}
		ids = append(ids, id)
	}

	items, err := h.serviceByIds.GetListingsByMasterIDs(ctx, ids)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to get listings by ids: %v", err)
	}

	return mapToGrpcFavoritesResponse(items), nil
}



func mapToGrpcFavoritesResponse(listings []incomingport.SearchItem) *storage_grpc.SearchItemsResponse {
	grpcItems := make([]*storage_grpc.SearchItem, 0, len(listings))

	for _, l := range listings {
		grpcItems = append(grpcItems, &storage_grpc.SearchItem{
			MasterId: l.MasterID.String(),
			DuplicatesCount: int32(l.DuplicatesCount),
			PriceUsd: l.PriceUSD,
			PriceByn: l.PriceBYN,
			PriceType: l.PriceType,
			Address: l.Address,
			Title: l.Title,
			ParsedAt: l.ParsedAt.Format(time.RFC3339),
			Status: l.Status,
			Images: l.Images,
		})
	}

	return &storage_grpc.SearchItemsResponse{
		Items: grpcItems,
	}
}


func mapToGrpcActualizationResponse(listings []incomingport.ActualizationListing) *storage_grpc.ListingsResponse {
	grpcItems := make([]*storage_grpc.Listing, 0, len(listings))

	for _, l := range listings {
		grpcItems = append(grpcItems, &storage_grpc.Listing{
			SourceId: l.SourceID,
			Source:   l.Source,
			AdLink:   l.AdLink,
		})
	}

	return &storage_grpc.ListingsResponse{
		Items: grpcItems,
	}
}
