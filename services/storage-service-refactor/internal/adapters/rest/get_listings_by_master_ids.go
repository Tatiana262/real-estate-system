package rest

import (
	// "encoding/json"
	// "net/http"
	"storage-service-refactor/internal/adapters/incomingport"
)

type GetListingsByMasterIdsHandler struct {
	service incomingport.ListingsByMasterIdsProcessor
}

func NewGetListingsByMasterIdsHandler(svc incomingport.ListingsByMasterIdsProcessor) *GetListingsByMasterIdsHandler {
	return &GetListingsByMasterIdsHandler{
		service: svc,
	}
}

// func (h *GetListingsByMasterIdsHandler) GetListingsByMasterIds(w http.ResponseWriter, r *http.Request) {
// 	var req incomingport.GetByMasterIDsRequest
// 	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// 		WriteJSONError(w, http.StatusBadRequest, "Invalid JSON body")
// 		return
// 	}

// 	items, err := h.service.GetListingsByMasterIDs(r.Context(), req)
// 	if err != nil {
// 		handleServiceError(w, err)
// 		return
// 	}

// 	RespondWithJSON(w, http.StatusOK, items)
// }