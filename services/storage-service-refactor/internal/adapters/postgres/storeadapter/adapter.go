package storeadapter

import (
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const dbTimeout = 10 * time.Second

type StoreAdapter struct {
	pool *pgxpool.Pool
}

func NewStoreAdapter(dbPool *pgxpool.Pool) (*StoreAdapter, error) {
	if dbPool == nil {
		return nil, fmt.Errorf("dbPool cannot be nil")
	}
	
	return &StoreAdapter{pool: dbPool}, nil
}


