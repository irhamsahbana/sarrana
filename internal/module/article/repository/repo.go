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

func (r *articleRepository) DeleteArticle(ctx context.Context, req *entity.ArticleByIdRequest) error {
	panic("TODO: Implement")
}

func (r *articleRepository) GetArticles(ctx context.Context, req *entity.GetArticlesRequest) (entity.GetArticlesResponse, error) {
	type dao struct {
		TotalData int `db:"total_data"`
		entity.Article
	}

	var (
		res    entity.GetArticlesResponse
		offset = (req.Page - 1) * req.Paginate
		data   = make([]dao, 0, req.Paginate)
		query  strings.Builder
		args   = make([]any, 0, 5)
	)
	res.Items = make([]entity.Article, 0, req.Paginate)

	query.WriteString(`
		SELECT
			COUNT(*) OVER() AS total_data,
			a.id,
			ac.id AS category_id,
			ac.name AS category,
			a.title,
			CONCAT(u.first_name, ' ', u.last_name) AS creator,
			a.created_at
		FROM articles a
		LEFT JOIN
			article_categories ac
			ON a.article_category_id = ac.id
		LEFT JOIN
			users u
			ON a.user_id = u.id
		WHERE
			1 = 1
	`)

	if req.CategoryId != "" {
		query.WriteString(` AND a.article_category_id = ?`)
		args = append(args, req.CategoryId)
	}

	if req.Title != "" {
		query.WriteString(` AND a.title ILIKE ?`)
		args = append(args, "%"+req.Title+"%")
	}

	orderMap := map[string]string{
		"title":      "a.title",
		"created_at": "a.created_at",
	}

	if req.SortBy != "" {
		if order, ok := orderMap[req.SortBy]; ok {
			query.WriteString(` ORDER BY ` + order + ` ` + req.SortType)
		} else {
			query.WriteString(` ORDER BY a.created_at` + ` ` + req.SortType)
		}
	} else {
		query.WriteString(` ORDER BY a.created_at` + ` ` + req.SortType)
	}

	query.WriteString(` LIMIT ? OFFSET ?`)
	args = append(args, req.Paginate, offset)

	// log args
	log.Debug().Any("args", args).Msg("repo::GetArticles - Args")
	err := r.db.SelectContext(ctx, &data, r.db.Rebind(query.String()), args...)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetArticles - Error while fetching articles")
		return res, err
	}

	for _, d := range data {
		res.Items = append(res.Items, d.Article)
	}

	if len(res.Items) > 0 {
		res.Meta.TotalData = data[0].TotalData
	}

	res.Meta.CountTotalPage(req.Page, req.Paginate, res.Meta.TotalData)

	return res, nil
}

func (r *articleRepository) GetArticle(ctx context.Context, req *entity.ArticleByIdRequest) (entity.GetArticleResponse, error) {
	var res entity.GetArticleResponse

	query := `
		SELECT
			a.id,
			ac.id AS category_id,
			ac.name AS category,
			a.title,
			a.body,
			CONCAT(u.first_name, ' ', u.last_name) AS creator,
			a.created_at
		FROM articles a
		LEFT JOIN
			article_categories ac
			ON a.article_category_id = ac.id
		LEFT JOIN
			users u
			ON a.user_id = u.id
		WHERE
			a.id = ?
	`

	err := r.db.GetContext(ctx, &res, r.db.Rebind(query), req.Id)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Warn().Err(err).Any("payload", req).Msg("repo::GetArticle - Article not found")
			return res, errmsg.NewHttpErrors(404).Message("Article not found")
		}
		log.Error().Err(err).Any("payload", req).Msg("repo::GetArticle - Error while fetching article")
		return res, err
	}

	return res, nil
}
