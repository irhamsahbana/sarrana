package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	pkg "codebase-app/pkg"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *ProductRepository) AdminProductList(ctx context.Context, req *dto.AdminProductListRequest) ([]*domain.Product, *dto.Meta, error) {
	var (
		args     = make(map[string]interface{})
		products = make([]*domain.Product, 0)
		meta     = &dto.Meta{}
	)

	args["limit"] = req.Paginate
	args["offset"] = (req.Page - 1) * req.Paginate

	query := `
	SELECT
		COUNT(*) OVER() AS total,
		ulid,
		part_number,
		manufacturer,
		supplier,
		packaging,
		available_quantity,
		minimal_order_quantity,
		date_code
	FROM
		products
	WHERE
		deleted_at IS NULL
	`

	if req.Keyword != "" {
		query += ` AND keyword_tsvector @@ to_tsquery('english', :keyword)`
		args["keyword"] = pkg.FormatKeywords(req.Keyword)
	}

	query += ` ORDER BY ` + req.SortBy + ` ` + req.SortType + ` LIMIT :limit OFFSET :offset`

	rows, err := r.db.NamedQueryContext(ctx, query, args)
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductRepository-AdminProductList - Error while getting products")
		return nil, nil, err
	}

	for rows.Next() {
		var product domain.Product
		err = rows.Scan(
			&meta.TotalData,
			&product.Ulid,
			&product.PartNumber,
			&product.Manufacturer,
			&product.Supplier,
			&product.Packaging,
			&product.AvailableQty,
			&product.MinimalOrderQty,
			&product.DateCode,
		)
		if err != nil {
			log.Error().Err(err).Msg("repository::ProductRepository-AdminProductList - Error while scanning products")
			return nil, nil, err
		}

		products = append(products, &product)
	}

	meta.Paginate = req.Paginate
	meta.Page = req.Page
	meta.TotalPage = dto.TotalPage(meta.TotalData, req.Paginate)

	return products, meta, nil
}
