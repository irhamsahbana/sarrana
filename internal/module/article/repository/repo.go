package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/article/ports"

	"github.com/jmoiron/sqlx"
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
