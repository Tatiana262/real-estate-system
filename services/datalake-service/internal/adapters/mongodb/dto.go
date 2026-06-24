package mongodbadapter

import (
	"time"

	"datalake-service/internal/domain/aggregate"
)

type ListingVersionDoc struct {
	ID           string                 `bson:"_id"` // Наш UUID v5
	Source       string                 `bson:"source"`
	SourceAdID   string                 `bson:"source_ad_id"`
	Category     string                 `bson:"category"`
	FirstSeenAt  time.Time              `bson:"first_seen_at"`
	LastSeenAt   time.Time              `bson:"last_seen_at"`
	ContentHash  string                 `bson:"content_hash"`
	SemanticHash string                 `bson:"semantic_hash"`
	Status       string					`bson:"status"`
	RawData      map[string]interface{} `bson:"raw_data"`
}

type AggregationResult struct {
	ID struct {
		Source     string `bson:"source"`
		SourceAdID string `bson:"source_ad_id"`
	} `bson:"_id"`
	LatestDoc ListingVersionDoc `bson:"latest_doc"`
}

func mapVersionToDoc(lst *aggregate.Listing) *ListingVersionDoc {
	latest := lst.LatestVersion()

	return &ListingVersionDoc{
		ID:           latest.ID(),
		Source:       string(lst.ID().Source),
		SourceAdID:   lst.ID().SourceAdID,
		Category:     latest.Category(),
		FirstSeenAt:  latest.FirstSeenAt(),
		LastSeenAt:   latest.LastSeenAt(),
		ContentHash:  latest.ContentHash(),
		SemanticHash: latest.SemanticHash(),
		Status:       string(latest.Status()),
		RawData:      latest.RawData().GetPayload(),
	}
}
