package repository

import (
	"codebase-app/internal/module/article/entity"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/rs/zerolog/log"
)

func (r *articleRepository) GetArticle(ctx context.Context, req *entity.ArticleByIdRequest) (entity.GetArticleResponse, error) {
	var res entity.GetArticleResponse
	res.Tags = make([]entity.ArticleTag, 0)

	query := `
		SELECT
			a.id,
			ac.id AS category_id,
			ac.name AS category,
			a.title,
			a.image_url,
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
			AND a.deleted_at IS NULL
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

	query = `
		SELECT
			t.id,
			t.title
		FROM article_tags at
		LEFT JOIN
			tags t
			ON at.tag_id = t.id
		WHERE
			at.article_id = ?
	`

	err = r.db.SelectContext(ctx, &res.Tags, r.db.Rebind(query), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::GetArticle - Error while fetching article tags")
		return res, err
	}

	return res, nil
}
