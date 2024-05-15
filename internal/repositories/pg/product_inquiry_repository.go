package pg

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/ports"

	"github.com/jmoiron/sqlx"
)

type ProductInquiryRepository struct {
	db *sqlx.DB
}

func NewProductInquiryRepository() ports.ProductInquiryRepository {
	return &ProductInquiryRepository{db: adapter.Adapters.VenatronicsPostgres}
}
