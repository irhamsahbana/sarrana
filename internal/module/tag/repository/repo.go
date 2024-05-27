package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/tag/domain"
	"codebase-app/internal/module/tag/ports"
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type tagRepo struct {
	db *sqlx.DB
}

func NewTagRepo() ports.TagRepository {
	return &tagRepo{
		db: adapter.Adapters.CrownersPostgres,
	}
}

func (r *tagRepo) TagList(ctx context.Context) ([]domain.Tag, error) {
	var (
		tags = make([]domain.Tag, 0)
	)

	err := r.db.SelectContext(ctx, &tags, "SELECT * FROM tags")
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Msg("repository::tagRepo-TagList No tag found")
			return tags, nil
		}
		log.Error().Err(err).Msg("repository::tagRepo-TagList Error while getting tag list")
		return nil, err
	}

	return tags, nil
}
