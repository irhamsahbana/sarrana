package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (r *ProductInquiryRepository) GetHotProducts(ctx context.Context, req *dto.HotProductInquiryRequest) ([]*domain.Product, error) {
	var (
		products = make([]*domain.Product, 0)
	)

	query := `
		SELECT
			p.ulid AS ulid,
			p.part_number AS part_number,
			p.slug_product AS slug_product,
			p.slug_part_number AS slug_part_number
		FROM
			product_inquiries pi
		LEFT JOIN
			products p ON pi.product_ulid = p.ulid
		WHERE
			pi.product_ulid IS NOT NULL
		GROUP BY
			p.ulid,
			p.part_number,
			p.slug_product,
			p.slug_part_number
		ORDER BY
			COUNT(pi.product_ulid) DESC
		LIMIT $1
	`

	err := r.db.SelectContext(ctx, &products, query, req.Take)
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductInquiryRepository-GetHotProducts unable to get hot products")
		return nil, err
	}

	return products, nil
}
