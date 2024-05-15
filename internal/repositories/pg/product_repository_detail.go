package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"

	"github.com/rs/zerolog/log"
)

func (r *ProductRepository) FindProductDetail(ctx context.Context, req *dto.ProductDetailRequest) (*domain.Product, error) {
	var product domain.Product
	query := `
	SELECT
		part_number,
		description,
		date_code,
		packaging,
		manufacturer,
		available_quantity,
		slug_part_number,
		slug_product
	FROM
		products
	WHERE
		slug_product = $1 AND
		deleted_at IS NULL
		`

	if req.WithSoftDelete {
		query = `
		SELECT
			part_number,
			description,
			date_code,
			packaging,
			manufacturer,
			available_quantity,
			slug_part_number,
			slug_product
		FROM
			products
		WHERE
			slug_product = $1
		`
	}

	err := r.db.GetContext(ctx, &product, query, req.SlugProduct)
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductRepository-FindProductDetail - Error while getting product detail")
		if err == sql.ErrNoRows {
			log.Error().Err(err).Msg("repository::ProductRepository-FindProductDetail - Product not found")
			return nil, errmsg.ErrNotFound
		}
		return nil, err
	}

	return &product, nil
}
