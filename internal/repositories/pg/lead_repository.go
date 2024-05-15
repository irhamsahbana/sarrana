package pg

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/ports"

	"github.com/jmoiron/sqlx"
)

type LeadRepository struct {
	db *sqlx.DB
}

func NewLeadRepository() ports.LeadRepository {
	return &LeadRepository{db: adapter.Adapters.VenatronicsPostgres}
}
