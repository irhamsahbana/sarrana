package repository

import (
	"codebase-app/internal/module/article/entity"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *articleRepository) DeleteArticle(ctx context.Context, req *entity.DeleteArticleRequest) error {
	query := `
		UPDATE articles
		SET deleted_at = NOW()
		WHERE id = ?
	`

	_, err := r.db.ExecContext(ctx, r.db.Rebind(query), req.Id)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repo::DeleteArticle - Error while deleting article")
		return err
	}

	return nil
}
