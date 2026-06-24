package storageclient

// import (
// 	"bytes"
// 	"context"
// 	"encoding/json"
// 	"fmt"
// 	"net/http"
// 	"time"

// 	"favorites-service-refactor/internal/contextkeys"
// 	"favorites-service-refactor/internal/domain/entity"
// 	"favorites-service-refactor/internal/service/outgoingport"

// 	"github.com/google/uuid"
// )

// const storageTimeout = 100 * time.Second

// type StorageClientAdapter struct {
// 	client  *http.Client
// 	baseURL string
// }

// func NewStorageClientAdapter(baseURL string) *StorageClientAdapter {
// 	return &StorageClientAdapter{
// 		client: &http.Client{
// 			Timeout: storageTimeout,
// 		},
// 		baseURL: baseURL,
// 	}
// }

// func (a *StorageClientAdapter) GetObjectsByMasterIDs(ctx context.Context, masterIDs []uuid.UUID) ([]entity.ListingCard, error) {
// 	traceID := contextkeys.TraceIDFromContext(ctx)

// 	if len(masterIDs) == 0 {
// 		return []entity.ListingCard{}, nil
// 	}

// 	reqBody := GetListingsRequest{
// 		MasterIDs: masterIDs,
// 	}

// 	jsonData, err := json.Marshal(reqBody)
// 	if err != nil {
// 		return nil, fmt.Errorf("%w: failed to marshal request: %v", outgoingport.ErrDataUnprocessable, err)
// 	}

// 	// 2. Создаем HTTP запрос.
// 	// Важно передать ctx, чтобы отменить запрос, если пользователь закрыл страницу.
// 	url := fmt.Sprintf("%s/api/v1/listings/by-ids", a.baseURL)
// 	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(jsonData))
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to create http request: %w", err)
// 	}

// 	req.Header.Set("Content-Type", "application/json")
// 	if traceID != "" {
// 		req.Header.Set("X-Trace-ID", traceID)
// 	}

// 	resp, err := a.client.Do(req)
// 	if err != nil {
// 		return nil, fmt.Errorf("%w: %v", outgoingport.ErrStorageInfrastructureFailure, err)
// 	}
// 	defer resp.Body.Close()

// 	if resp.StatusCode != http.StatusOK {
// 		return nil, fmt.Errorf("storage service returned non-200 status: %d", resp.StatusCode)
// 	}

// 	var listingsDto []ListingCardsResponse
// 	if err := json.NewDecoder(resp.Body).Decode(&listingsDto); err != nil {
// 		return nil, fmt.Errorf("%w: failed to decode response from storage service: %v", outgoingport.ErrDataUnprocessable, err)
// 	}

// 	listings := make([]entity.ListingCard, 0, len(listingsDto))
// 	for _, lst := range listingsDto {
// 		listings = append(listings, entity.ListingCard{
// 			MasterID: lst.MasterID,
// 			DuplicatesCount: lst.DuplicatesCount,
// 			PriceUSD: lst.PriceUSD,
// 			PriceBYN: lst.PriceBYN,
// 			Images: lst.Images,
// 			Address: lst.Address,
// 			Title: lst.Title,
// 			ParsedAt: lst.ParsedAt,
// 			Status: lst.Status,
// 		})
// 	}

// 	return listings, nil
// }
