package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"net/http"

	"github.com/rs/zerolog/log"
)

func (r *ProductRepository) AdminProductDetail(ctx context.Context, req *dto.AdminProductDetailRequest) (*domain.Product, error) {
	var product domain.Product

	query := `
	SELECT
		ulid,
		part_number,
		manufacturer,
		supplier,
		description,
		available_quantity,
		minimal_order_quantity,
		price,
		date_code,
		packaging,
		note,
		datasheet_path
	FROM
		products
	WHERE
		ulid = $1 AND
		deleted_at IS NULL
		`

	if req.WithSoftDelete {
		query = `
			SELECT
				ulid,
				part_number,
				manufacturer,
				supplier,
				description,
				available_quantity,
				minimal_order_quantity,
				price,
				date_code,
				packaging,
				note,
				datasheet_path
			FROM
				products
			WHERE
				ulid = $1 AND
				deleted_at IS NULL
		`
	}

	err := r.db.GetContext(ctx, &product, query, req.Ulid)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Error().Err(err).Msg("repository::ProductRepository-AdminProductDetail - Product not found")
			return nil, errmsg.NewHttpErrors(http.StatusNotFound, "ulid", "product not found.")
		}

		log.Error().Err(err).Msg("repository::ProductRepository-AdminProductDetail - Error while getting product detail")
		return nil, err
	}

	return &product, nil
}
