package pg

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/ports"

	"github.com/jmoiron/sqlx"
)

type ProductRepository struct {
	db *sqlx.DB
}

func NewProductRepository() ports.ProductRepository {
	return &ProductRepository{db: adapter.Adapters.VenatronicsPostgres}
}
