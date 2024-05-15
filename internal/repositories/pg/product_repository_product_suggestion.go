package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	pkg "codebase-app/pkg"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *ProductRepository) FindProductSuggestion(ctx context.Context, req *dto.ProductSuggestionRequest) ([]*domain.Product, error) {
	var (
		products = make([]*domain.Product, 0)
		args     = make([]interface{}, 0)
	)

	args = append(args, req.Take)

	query := `
	SELECT
		part_number,
		slug_product,
		slug_part_number
	FROM
		products
	WHERE
		deleted_at IS NULL
	`

	if req.Keyword != "" {
		query += ` AND keyword_tsvector @@ to_tsquery('english', $2)`
		formattedKeywords := pkg.FormatKeywords(req.Keyword)
		args = append(args, formattedKeywords)
	}

	query += `LIMIT $1`

	err := r.db.SelectContext(ctx, &products, query, args...)
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductRepository-FindProductSuggestion - Error while getting product suggestion")
		return nil, err
	}

	return products, nil
}
