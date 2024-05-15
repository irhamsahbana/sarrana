package pg

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"
	"time"

	"github.com/rs/zerolog/log"
)

func (r *ProductRepository) AdminUpdateProduct(ctx context.Context, req *dto.AdminUpdateProductRequest) (*domain.Product, error) {
	var (
		p   = &domain.Product{}
		now = time.Now().UTC()
	)
	// Note: we don't need to update slug_part_number to optimize the SEO
	query := `
		UPDATE products
		SET
			part_number = :part_number,
			manufacturer = :manufacturer,
			supplier = :supplier,
			description = :description,
			available_quantity = :available_quantity,
			minimal_order_quantity = :minimal_order_quantity,
			price = :price,
			date_code = :date_code,
			packaging = :packaging,
			note = :note,
			updated_at = :updated_at
		WHERE
			ulid = :ulid
	`

	p.PartNumber = req.PartNumber
	p.Supplier = req.Supplier
	p.Manufacturer = req.Manufacturer
	p.Description = req.Description
	p.AvailableQty = req.AvailableQty
	p.MinimalOrderQty = req.MinimalOrderQty
	p.Price = req.Price
	p.DateCode = req.DateCode
	p.Packaging = req.Packaging
	p.Note = req.Note
	p.UpdatedAt = now
	p.Ulid = req.Ulid

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductRepository-AdminUpdateProduct - Error while preparing query")
		return nil, err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, p)
	if err != nil {
		log.Error().Err(err).Msg("repository::ProductRepository-AdminUpdateProduct - Error while executing query")
		return nil, err
	}

	return p, nil
}
