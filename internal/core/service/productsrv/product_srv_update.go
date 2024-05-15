package productsrv

import (
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *ProductService) AdminUpdateProduct(ctx context.Context, req *dto.AdminUpdateProductRequest) (*dto.AdminUpdateProductResponse, error) {
	var (
		res = &dto.AdminUpdateProductResponse{}
	)

	_, err := s.repo.AdminProductDetail(ctx, &dto.AdminProductDetailRequest{Ulid: req.Ulid})
	if err != nil {
		log.Warn().Err(err).Msg("service::ProductService-AdminUpdateProduct - Error while getting product detail")
		return nil, err
	}

	p, err := s.repo.AdminUpdateProduct(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ProductService-AdminUpdateProduct - Error while updating product")
		return nil, err
	}

	res.PartNumber = p.PartNumber
	res.Manufacturer = p.Manufacturer
	res.Supplier = p.Supplier
	res.Description = p.Description
	res.AvailableQty = p.AvailableQty
	res.MinimalOrderQty = p.MinimalOrderQty
	res.Price = p.Price
	res.DateCode = p.DateCode
	res.Packaging = p.Packaging
	res.Note = p.Note

	return res, nil
}
