package entity

import (
	"fmt"
	"time"

	"datalake-service/internal/domain/errorsx"
	"datalake-service/internal/domain/valueobject"

	"github.com/google/uuid"
)

var (
	NoiseFields    = []string{"created_at", "updated_at"}
	SemanticFields = []string{"title", "headline", "description"}
)

var DatalakeNamespace = uuid.MustParse("8a4f1b2c-9e3d-4b5a-a1b2-c3d4e5f6a7b8")

type ListingVersion struct {
	id           string
	category     string
	firstSeenAt  time.Time
	lastSeenAt   time.Time
	contentHash  string
	semanticHash string
	rawData      valueobject.RawData
	status       valueobject.Status
}

// NewListingVersion вызывается, когда мы решили создать НОВУЮ запись в истории
func NewListingVersion(adID valueobject.AdID, category string, rawData valueobject.RawData, status valueobject.Status) *ListingVersion {
	now := time.Now().UTC()
	contentHash := rawData.CalculateContentHash(NoiseFields)

	uniqueString := fmt.Sprintf("%s-%s-%s-%s", adID.Source.String(), adID.SourceAdID, contentHash, status)
	id := uuid.NewSHA1(DatalakeNamespace, []byte(uniqueString)).String()

	return &ListingVersion{
		id:           id,
		category:     category,
		firstSeenAt:  now,
		lastSeenAt:   now,
		contentHash:  contentHash,
		semanticHash: rawData.CalculateSemanticHash(SemanticFields),
		rawData:      rawData,
		status:       status,
	}
}

func RestoreListingVersion(
	id string,
	category string,
	firstSeenAt time.Time,
	lastSeenAt time.Time,
	contentHash string,
	semanticHash string,
	rawData valueobject.RawData,
	status valueobject.Status,
) (*ListingVersion, error) {
	if id == "" {
		return nil, errorsx.ErrListingVersionIdEmpty
	}

	return &ListingVersion{
		id:           id,
		category:     category,
		firstSeenAt:  firstSeenAt,
		lastSeenAt:   lastSeenAt,
		contentHash:  contentHash,
		semanticHash: semanticHash,
		rawData:      rawData,
		status:       status,
	}, nil
}

// Ping обновляет время наблюдения (когда хэши совпали)
func (v *ListingVersion) Ping(seenAt time.Time, freshData valueobject.RawData) {
	if seenAt.After(v.lastSeenAt) {
		v.lastSeenAt = seenAt.UTC()
	}

	v.rawData = freshData
}

func (v *ListingVersion) ID() string { return v.id }
func (v *ListingVersion) Category() string { return v.category }
func (v *ListingVersion) FirstSeenAt() time.Time { return v.firstSeenAt }
func (v *ListingVersion) LastSeenAt() time.Time { return v.lastSeenAt }
func (v *ListingVersion) ContentHash() string { return v.contentHash }
func (v *ListingVersion) SemanticHash() string { return v.semanticHash }
func (v *ListingVersion) RawData() valueobject.RawData { return v.rawData }
func (v *ListingVersion) Status() valueobject.Status { return v.status }
