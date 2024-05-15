package pg

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/ports"

	"github.com/jmoiron/sqlx"
)

type AuthRepository struct {
	db *sqlx.DB
}

func NewAuthRepository() ports.AuthRepository {
	return &AuthRepository{db: adapter.Adapters.VenatronicsPostgres}
}
