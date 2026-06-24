package postgresadapter

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresFavoritesRepository - реализация порта для PostgreSQL.
type PostgresFavoritesRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresFavoritesRepository - конструктор.
func NewPostgresFavoritesRepository(pool *pgxpool.Pool) (*PostgresFavoritesRepository, error) {
	if pool == nil {
		return nil, fmt.Errorf("pgxpool.Pool cannot be nil")
	}
	return &PostgresFavoritesRepository{pool: pool}, nil
}
