package repository

import (
	"codebase-app/internal/module/article/entity"
	"context"
	"fmt"
	"strings"

	"github.com/rs/zerolog/log"
)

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
			a.deleted_at IS NULL
	`)

	if req.CategoryId != "" {
		query.WriteString(` AND a.article_category_id = ?`)
		args = append(args, req.CategoryId)
	}

	if req.Title != "" {
		query.WriteString(` AND a.title ILIKE ?`)
		args = append(args, "%"+req.Title+"%")
	}

	if req.Tags != nil && len(req.Tags) > 0 {
		query.WriteString(` AND a.id IN (SELECT article_id FROM article_tags WHERE tag_id IN (`)
		for i, tag := range req.Tags {
			if i > 0 && i < len(req.Tags) {
				query.WriteString(`, `)
			}
			query.WriteString(`?`)
			args = append(args, tag)

		}
		query.WriteString(`))`)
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

	fmt.Println(query.String())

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
