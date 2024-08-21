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

func (r *articleRepository) CreateArticle(ctx context.Context, req *entity.CreateArticleRequest) (entity.UpsertArticleResponse, error) {
	var res entity.UpsertArticleResponse

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repo::CreateArticle - Error while starting transaction")
		return res, err
	}
	defer func() {
		if err != nil {
			err := tx.Rollback()
			if err != nil {
				req.RemoveImage()
				log.Error().Err(err).Any("payload", req).Msg("repo::CreateArticle - Error while rolling back transaction")
			}
		} else {
			err := tx.Commit()
			if err != nil {
				req.RemoveImage()
				log.Error().Err(err).Any("payload", req).Msg("repo::CreateArticle - Error while committing transaction")
			}
		}
	}()

	query := `
		INSERT INTO articles (id, article_category_id, user_id, title, body, image_filename, image_url)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		RETURNING id
	`

	err = tx.QueryRowContext(ctx, r.db.Rebind(query),
		ulid.Make().String(),
		req.ArticleCategoryId,
		req.UserId,
		req.Title,
		adapter.Adapters.HTMLSanitizer.Sanitize(req.Body),
		req.ImageName,
		req.ImageUrl,
	).Scan(&res.Id)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateArticle - Error while inserting article")
		return res, err
	}

	query = `
		INSERT INTO article_tags (article_id, tag_id)
		VALUES (?, ?)
	`

	for _, tagId := range req.Tags {
		_, err = tx.ExecContext(ctx, r.db.Rebind(query), res.Id, tagId)
		if err != nil {
			req.RemoveImage()
			log.Error().Err(err).Any("payload", req).Msg("repo::CreateArticle - Error while inserting article tags")
			return res, err
		}
	}

	return res, nil
}

func (a *articleRepository) DeleteArticle(ctx context.Context, req *entity.ArticleByIdRequest) error {
	panic("TODO: Implement")
}

func (a *articleRepository) GetArticles(ctx context.Context, req *entity.GetArticlesRequest) (entity.GetArticlesResponse, error) {
	panic("TODO: Implement")
}

func (a *articleRepository) GetArticle(ctx context.Context, req *entity.ArticleByIdRequest) (entity.GetArticleResponse, error) {
	panic("TODO: Implement")
}
