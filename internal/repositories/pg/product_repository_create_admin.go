package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/rs/zerolog/log"
)

func (r *ProductRepository) AdminCreateProduct(ctx context.Context, req *dto.AdminCreateProductRequest) (*domain.Product, error) {
	var (
		ulidId = ulid.Make().String()
		p      = &domain.Product{}
		now    = time.Now().UTC()
	)

	year := time.Now().Year()                        // get month with leading zero
	month := fmt.Sprintf("%02d", time.Now().Month()) // get day with leading zero
	day := fmt.Sprintf("%02d", time.Now().Day())
	timestamp := fmt.Sprintf("%d%s%s", year, month, day)

	slugProduct := "vntrncs-single-" + timestamp + "-" + ulidId
	slugPartNumber := req.PartNumber
	slugPartNumber = strings.Trim(slugPartNumber, " ")
	slugPartNumber = strings.ReplaceAll(slugPartNumber, "+", "-")
	slugPartNumber = strings.ReplaceAll(slugPartNumber, "&", "-")
	slugPartNumber = strings.ReplaceAll(slugPartNumber, "/", "-")
	slugPartNumber = strings.ReplaceAll(slugPartNumber, "#", "-")

	query := `
		INSERT INTO
			products (
				ulid,
				user_id,
				slug_product,
				slug_part_number,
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
				created_at,
				updated_at
			)
		VALUES (
			:ulid, :user_id, :slug_product, :slug_part_number, :part_number, :manufacturer, :supplier, :description, :available_quantity, :minimal_order_quantity, :price, :date_code, :packaging, :note, :created_at, :updated_at
		)
		`

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductRepository-AdminCreateProduct - Error while preparing query")
		return nil, err
	}
	defer nstmt.Close()

	p.Ulid = ulidId
	p.UserId = req.UserId
	p.SlugProduct = slugProduct
	p.SlugPartNumber = slugPartNumber
	p.PartNumber = req.PartNumber
	p.Manufacturer = req.Manufacturer
	p.Supplier = req.Supplier
	p.Description = req.Description
	p.AvailableQty = req.AvailableQty
	p.MinimalOrderQty = req.MinimalOrderQty
	p.Price = req.Price
	p.DateCode = req.DateCode
	p.Packaging = req.Packaging
	p.Note = &req.Note
	p.CreatedAt = now
	p.UpdatedAt = now

	_, err = nstmt.ExecContext(ctx, p)
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductRepository-AdminCreateProduct - Error while executing query")
		return nil, err
	}

	return p, nil
}
