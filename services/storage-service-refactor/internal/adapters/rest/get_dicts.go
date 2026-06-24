package rest

import (
	"net/http"
	"net/url"

	"storage-service-refactor/internal/adapters/incomingport"

	"github.com/go-chi/chi/v5"
)

type GetDictsHandler struct {
	service incomingport.DictsProcessor
}

func NewGetDictsHandler(svc incomingport.DictsProcessor) *GetDictsHandler {
	return &GetDictsHandler{
		service: svc,
	}
}

func (h *GetDictsHandler) GetCommonDictionaries(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetCommonDictionaries(r.Context())
	if err != nil {
		handleServiceError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusOK, result)
}

func (h *GetDictsHandler) GetCategoryDictionaries(w http.ResponseWriter, r *http.Request) {
	cat := chi.URLParam(r, "category")

	result, err := h.service.GetCategoryDictionaries(r.Context(), cat)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusOK, result)
}

func (h *GetDictsHandler) GetLocationDictionaries(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filters := incomingport.LocationDictFilters{
		RegionSysName: getOptionalParam(q, "region"),
		District:      getOptionalParam(q, "district"),
		Locality:      getOptionalParam(q, "locality"),
		Subdistrict:   getOptionalParam(q, "subdistrict"),
	}

	result, err := h.service.GetLocationDictionaries(r.Context(), filters)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	RespondWithJSON(w, http.StatusOK, result)
}

func getOptionalParam(q url.Values, key string) *string {
	if val := q.Get(key); val != "" {
		return &val
	}
	return nil
}
