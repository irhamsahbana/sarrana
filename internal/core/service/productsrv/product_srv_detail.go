package productsrv

import (
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *ProductService) GetProductDetail(ctx context.Context, req *dto.ProductDetailRequest) (*dto.ProductDetailResponse, error) {
	product, err := s.repo.FindProductDetail(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ProductService-GetProductDetail - Error while getting product detail")
		return nil, err
	}

	productResponse := &dto.ProductDetailResponse{
		SlugProduct:    product.SlugProduct,
		SlugPartNumber: product.SlugPartNumber,
		DateCode:       product.DateCode,
		Packaging:      product.Packaging,
		PartNumber:     product.PartNumber,
		Manufacturer:   product.Manufacturer,
		Description:    product.Description,
		AvailableQty:   product.AvailableQty,
	}

	return productResponse, nil
}

func (s *ProductService) AdminProductDetail(ctx context.Context, req *dto.AdminProductDetailRequest) (*dto.AdminProductDetailResponse, error) {
	product, err := s.repo.AdminProductDetail(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ProductService-AdminProductDetail - Error while getting product detail")
		return nil, err
	}

	productResponse := &dto.AdminProductDetailResponse{
		Ulid:            product.Ulid,
		PartNumber:      product.PartNumber,
		Manufacturer:    product.Manufacturer,
		Supplier:        product.Supplier,
		Description:     product.Description,
		AvailableQty:    product.AvailableQty,
		MinimalOrderQty: product.MinimalOrderQty,
		Price:           product.Price,
		DateCode:        product.DateCode,
		Packaging:       product.Packaging,
		Note:            product.Note,
		DatasheetPath:   product.DatasheetPath,
	}

	return productResponse, nil
}
