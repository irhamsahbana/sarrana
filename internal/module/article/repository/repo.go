package repository

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/module/article/entity"
	"codebase-app/internal/module/article/ports"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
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
		INSERT INTO articles (id, article_category_id, user_id, title, body, image_filename, image_url, embedding, hashtags)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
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
		req.EmbeddedData,
		pq.Array(req.Hashtags),
	).Scan(&res.Id)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("repo::CreateArticle - Error while inserting article")
		return res, err
	}

	// query = `
	// 	INSERT INTO article_tags (article_id, tag_id)
	// 	VALUES (?, ?)
	// `

	// for _, tagId := range req.Tags {
	// 	_, err = tx.ExecContext(ctx, r.db.Rebind(query), res.Id, tagId)
	// 	if err != nil {
	// 		req.RemoveImage()
	// 		log.Error().Err(err).Any("payload", req).Msg("repo::CreateArticle - Error while inserting article tags")
	// 		return res, err
	// 	}
	// }

	return res, nil
}

func (r *articleRepository) UpdateArticle(ctx context.Context, req *entity.UpdateArticleRequest) (entity.UpsertArticleResponse, error) {
	var (
		res   entity.UpsertArticleResponse
		query strings.Builder
		args  = make([]any, 0, 6)
	)

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		log.Error().Err(err).Msg("repo::UpdateArticle - Error while starting transaction")
		return res, err
	}
	defer func() {
		if err != nil {
			err := tx.Rollback()
			if err != nil {
				req.RemoveImage()
				log.Error().Err(err).Any("payload", req).Msg("repo::UpdateArticle - Error while rolling back transaction")
			}
		} else {
			err := tx.Commit()
			if err != nil {
				req.RemoveImage()
				log.Error().Err(err).Any("payload", req).Msg("repo::UpdateArticle - Error while committing transaction")
			}
		}
	}()

	query.WriteString(`
		UPDATE articles
		SET
			article_category_id = ?,
			title = ?,
			body = ?,
			embedding = ?,
			hashtags = ?,
			updated_at = NOW()
	`)
	args = append(args, req.ArticleCategoryId, req.Title, adapter.Adapters.HTMLSanitizer.Sanitize(req.Body), req.EmbeddedData, pq.Array(req.Hashtags))

	// check if image is updated
	if req.ImageUrl != "" {
		query.WriteString(`, image_filename = ?, image_url = ?`)
		args = append(args, req.ImageName, req.ImageUrl)
	}

	query.WriteString(` WHERE id = ? RETURNING id`)
	args = append(args, req.Id)

	err = tx.QueryRowContext(ctx, r.db.Rebind(query.String()), args...).Scan(&res.Id)
	if err != nil {
		req.RemoveImage()
		req.EmbeddedData = nil
		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateArticle - Error while updating article")
		return res, err
	}

	query.Reset()

	// query.WriteString(`
	// 	DELETE FROM article_tags
	// 	WHERE article_id = ?
	// `)
	// _, err = tx.ExecContext(ctx, r.db.Rebind(query.String()), req.Id)
	// if err != nil {
	// 	req.RemoveImage()
	// 	log.Error().Err(err).Any("payload", req).Msg("repo::UpdateArticle - Error while deleting article tags")
	// 	return res, err
	// }

	// query.Reset()

	// query.WriteString(`
	// 	INSERT INTO article_tags (article_id, tag_id)
	// 	VALUES (?, ?)
	// `)

	// for _, tagId := range req.Tags {
	// 	_, err = tx.ExecContext(ctx, r.db.Rebind(query.String()), res.Id, tagId)
	// 	if err != nil {
	// 		req.RemoveImage()
	// 		log.Error().Err(err).Any("payload", req).Msg("repo::UpdateArticle - Error while inserting article tags")
	// 		return res, err
	// 	}
	// }

	return res, nil
}

func (r *articleRepository) GetArticleResult(ctx context.Context, req *entity.ArticleByIdRequest) (entity.ArticleResult, error) {
	var res entity.ArticleResult

	query := `
		SELECT
			a.id,
			a.image_filename,
			a.image_url
		FROM articles a
		WHERE a.id = ?
	`

	err := r.db.GetContext(ctx, &res, r.db.Rebind(query), req.Id)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", req).Msg("repo::GetArticleResult - Article not found")
			return res, errmsg.NewHttpErrors(400).Message("Article not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::GetArticleResult - Error while fetching article")
		return res, err
	}

	return res, nil
}

func (r *articleRepository) GetArticleCategories(ctx context.Context) ([]entity.ArticleCategories, error) {
	var res []entity.ArticleCategories

	query := `
		SELECT
			ac.id,
			ac.name
		FROM article_categories ac
	`

	err := r.db.SelectContext(ctx, &res, r.db.Rebind(query))
	if err != nil {
		log.Error().Err(err).Msg("repo::GetArticleCategories - Error while fetching article categories")
		return res, err
	}

	return res, nil
}
