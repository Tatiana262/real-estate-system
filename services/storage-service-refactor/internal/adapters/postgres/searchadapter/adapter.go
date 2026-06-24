package searchadapter

import (
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const dbTimeout = 10 * time.Second

type SearchAdapter struct {
	pool *pgxpool.Pool
}

func NewSearchAdapter(dbPool *pgxpool.Pool) (*SearchAdapter, error) {
	if dbPool == nil {
		return nil, fmt.Errorf("dbPool cannot be nil")
	}
	
	return &SearchAdapter{pool: dbPool}, nil
}