package productsrv

import (
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *ProductService) AdminCreateProduct(ctx context.Context, req *dto.AdminCreateProductRequest) (*dto.AdminCreateProductResponse, error) {
	var (
		res  = &dto.AdminCreateProductResponse{}
		note = ""
	)
	p, err := s.repo.AdminCreateProduct(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ProductService-AdminCreateProduct - Error while creating product")
		return nil, err
	}

	if p.Note != nil {
		note = *p.Note
	}

	res.Ulid = p.Ulid
	res.PartNumber = p.PartNumber
	res.Manufacturer = p.Manufacturer
	res.Supplier = p.Supplier
	res.Description = p.Description
	res.AvailableQty = p.AvailableQty
	res.MinimalOrderQty = p.MinimalOrderQty
	res.Price = p.Price
	res.DateCode = p.DateCode
	res.Packaging = p.Packaging
	res.Note = note

	return res, nil
}
