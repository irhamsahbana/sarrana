package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/article/entity"
	"codebase-app/internal/module/article/ports"
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

var _ ports.ArticleRepository = &articleRepository{}

type articleRepository struct {
	db *sqlx.DB
}

func NewArticleRepository() *articleRepository {
	return &articleRepository{
		db: adapter.Adapters.CrownersPostgres,
	}
}

func (r *articleRepository) CreateArticle(ctx context.Context, req *entity.CreateArticleRequest) (entity.CreateArticleResponse, error) {
	var res entity.CreateArticleResponse

	query := `
		INSERT INTO articles (id, user_id, title, body)
		VALUES (?, ?, ?, ?)
		RETURNING id
	`

	err := r.db.QueryRowContext(ctx, r.db.Rebind(query),
		ulid.Make().String(),
		req.UserId,
		req.Title,
		adapter.Adapters.HTMLSanitizer.Sanitize(req.Body),
	).Scan(&res.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateArticle - Error while inserting article")
		return res, err
	}

	return res, nil
}
