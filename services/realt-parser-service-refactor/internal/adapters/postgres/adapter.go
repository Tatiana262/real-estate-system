package postgresadapter

import (
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const dbTimeout = 10 * time.Second

type PostgresAdapter struct {
	dbPool *pgxpool.Pool
}

func NewPostgresAdapter(dbPool *pgxpool.Pool) (*PostgresAdapter, error) {
	if dbPool == nil {
		return nil, fmt.Errorf("dbPool cannot be nil")
	}
	return &PostgresAdapter{dbPool: dbPool}, nil
}
