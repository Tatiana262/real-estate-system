package entity

import (
	"time"

	"github.com/google/uuid"
)

type FavoritesRecord struct {
	UserID         uuid.UUID
	MasterObjectID uuid.UUID
	CreatedAt      time.Time
}
