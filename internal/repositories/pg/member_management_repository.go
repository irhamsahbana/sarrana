package pg

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/ports"

	"github.com/jmoiron/sqlx"
)

type MemberManagementRepository struct {
	db *sqlx.DB
}

func NewMemberManagementRepository() ports.MemberManagementRepository {
	return &MemberManagementRepository{
		db: adapter.Adapters.VenatronicsPostgres,
	}
}
