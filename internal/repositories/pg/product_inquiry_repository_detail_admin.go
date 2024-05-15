package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"net/http"

	"github.com/rs/zerolog/log"
)

func (r *ProductInquiryRepository) AdminProductInquiryDetail(ctx context.Context, ProductInquiryUlid string) (*domain.ProductInquiryDetail, error) {
	var (
		data = &domain.ProductInquiryDetail{}
	)

	query := `
		SELECT
			u.id AS user_id,
			u.first_name AS first_name,
			u.last_name AS last_name,
			u.email AS email,
			p.ulid AS product_ulid,
			p.part_number AS part_number,
			p.manufacturer AS manufacturer,
			p.supplier AS supplier,
			p.description AS description,
			p.available_quantity AS available_quantity,
			p.minimal_order_quantity AS minimal_order_quantity,
			p.date_code AS date_code,
			p.packaging AS packaging,
			p.price AS price,
			pi.quantity AS quantity,
			pi.country AS country,
			pi.phone AS phone,
			pi.message AS message,
			pi.target_price AS target_price,
			pi.action_taken AS action_taken,
			pi.created_at AS created_at,
			pi.updated_at AS updated_at
		FROM
			product_inquiries pi
		LEFT JOIN
			products p ON pi.product_ulid = p.ulid
		LEFT JOIN
			users u ON pi.user_id = u.id
		WHERE
			pi.ulid = $1
	`

	err := r.db.GetContext(ctx, data, query, ProductInquiryUlid)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Error().Err(err).Msg("repository::ProductInquiryRepository-AdminProductInquiryDetail product inquiry not found")
			return nil, errmsg.NewHttpErrors(http.StatusNotFound, "ulid", "Product inquiry not found.")
		}

		log.Error().Err(err).Msg("repository::ProductInquiryRepository-AdminProductInquiryDetail unable to get product inquiry detail")
		return nil, err
	}

	return data, nil
}
