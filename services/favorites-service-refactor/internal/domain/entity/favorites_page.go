package entity

import "github.com/google/uuid"

type FavoritesIdsPage struct {
	MasterObjectIDs []uuid.UUID
	TotalCount      int64
	CurrentPage     int
	ItemsPerPage    int
}
