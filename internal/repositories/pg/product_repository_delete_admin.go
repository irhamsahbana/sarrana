package pg

import (
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *ProductRepository) AdminDeleteProduct(ctx context.Context, req *dto.AdminDeleteProductRequest) error {
	query := `
		UPDATE products
		SET deleted_at = NOW()
		WHERE ulid = :ulid AND deleted_at IS NULL
	`

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductRepository-AdminDeleteProduct - Error while preparing query")
		return err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, map[string]interface{}{"ulid": req.Ulid})
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductRepository-AdminDeleteProduct - Error while executing query")
		return err
	}

	return nil
}
