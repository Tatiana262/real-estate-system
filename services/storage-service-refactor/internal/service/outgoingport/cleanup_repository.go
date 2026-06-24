package outgoingport

import "context"

type CleanupRepository interface {
	DeleteOldArchivedClusters(ctx context.Context, retentionDays int) (int64, error)
}