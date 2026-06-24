package incomingport

import (
	"context"

	"github.com/google/uuid"
)

type ActualizationListing struct {
	SourceID string
	Source   string
	AdLink   string
}

type ActualizationProcessor interface {
	GetOldest(ctx context.Context, status string, limit int, category string, location string, source string) ([]ActualizationListing, error)
	GetClusterLinks(ctx context.Context, masterID uuid.UUID) ([]ActualizationListing, error)
}
