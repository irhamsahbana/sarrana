package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"net/http"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *ProductInquiryRepository) CreateProductInquiry(ctx context.Context, req *dto.ProductInquiryRequest) (*domain.ProductInquiry, *domain.Product, *domain.User, error) {
	var (
		productInquiry = &domain.ProductInquiry{}
		product        = &domain.Product{}
		user           = &domain.User{}
	)

	ulidId := ulid.Make().String()
	productInquiry.Ulid = ulidId
	productInquiry.UserId = req.UserId
	productInquiry.Country = req.Country
	productInquiry.Quantity = req.Quantity
	productInquiry.PartNumber = req.PartNumber
	targetPrice := req.TargetPrice
	productInquiry.TargetPrice = *targetPrice
	productInquiry.Phone = req.Phone
	productInquiry.Message = req.Message

	// QUERY PRODUCT
	if req.SlugProduct != nil {
		query := `SELECT ulid, user_id, part_number, manufacturer, slug_product FROM products WHERE slug_product = $1`
		err := r.db.GetContext(ctx, product, query, req.SlugProduct)
		if err != nil {
			if err == sql.ErrNoRows {
				log.Error().Err(err).Msg("repository::ProductInquiryRepository-CreateProductInquiry product not found")
				return nil, nil, nil, errmsg.NewHttpErrors(http.StatusNotFound, "slug_product", "product not found.")
			}

			log.Error().Err(err).Msg("repository::ProductInquiryRepository-CreateProductInquiry unable to get product")
			return nil, nil, nil, err
		}

		productUlid := product.Ulid
		productInquiry.ProductUlid = &productUlid
	}

	// QUERY PRODUCT INQUIRY
	query := `
		INSERT INTO product_inquiries
		(
			ulid,
			user_id,
			product_ulid,
			part_number,
			country,
			quantity,
			target_price,
			phone,
			message
		)
		VALUES (:ulid, :user_id, :product_ulid, :part_number, :country, :quantity, :target_price, :phone, :message)
	`

	_, err := r.db.NamedExecContext(ctx, query, productInquiry)
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductInquiryRepository-CreateProductInquiry unable to create product inquiry")
		return nil, nil, nil, err
	}

	err = r.db.GetContext(ctx, productInquiry, "SELECT * FROM product_inquiries WHERE ulid = $1", ulidId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Error().Err(err).Msg("repository::ProductInquiryRepository-CreateProductInquiry product inquiry not found")
			return nil, nil, nil, errmsg.NewHttpErrors(http.StatusNotFound, "ulid", "product inquiry not found.")
		}

		log.Error().Err(err).Msg("repository::ProductInquiryRepository-CreateProductInquiry unable to get product inquiry")
		return nil, nil, nil, err
	}

	// QUERY USER
	err = r.db.GetContext(ctx, user, "SELECT * FROM users WHERE id = $1", productInquiry.UserId)
	if err != nil {
		if err == sql.ErrNoRows {
			log.Error().Err(err).Msg("repository::ProductInquiryRepository-CreateProductInquiry user not found")
			return nil, nil, nil, errmsg.NewHttpErrors(http.StatusNotFound, "user_id", "user not found.")
		}

		log.Error().Err(err).Msg("repository::ProductInquiryRepository-CreateProductInquiry unable to get user")
		return nil, nil, nil, err
	}

	return productInquiry, product, user, nil
}
