package productsrv

import (
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *ProductService) GetAllProductList(ctx context.Context, req *dto.ProductListRequest) ([]*dto.ProductListResponse, *dto.Meta, error) {
	products, meta, err := s.repo.FindAllList(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ProductService-GetAllProductList - Error while getting products")
		return nil, nil, err
	}

	productsResponse := make([]*dto.ProductListResponse, 0)
	for _, product := range products {
		productsResponse = append(productsResponse, &dto.ProductListResponse{
			SlugProduct:    product.SlugProduct,
			SlugPartNumber: product.SlugPartNumber,
			PartNumber:     product.PartNumber,
			Manufacturer:   product.Manufacturer,
			Description:    product.Description,
			AvailableQty:   product.AvailableQty,
		})
	}

	return productsResponse, meta, nil
}

func (s *ProductService) AdminProductList(ctx context.Context, req *dto.AdminProductListRequest) ([]*dto.AdminProductListResponse, *dto.Meta, error) {
	var (
		productsResponse = make([]*dto.AdminProductListResponse, 0)
	)
	products, meta, err := s.repo.AdminProductList(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ProductService-AdminProductList - Error while getting products")
		return nil, nil, err
	}

	for _, product := range products {
		productsResponse = append(productsResponse, &dto.AdminProductListResponse{
			Ulid:            product.Ulid,
			PartNumber:      product.PartNumber,
			Manufacturer:    product.Manufacturer,
			Supplier:        product.Supplier,
			Packaging:       product.Packaging,
			AvailableQty:    product.AvailableQty,
			MinimalOrderQty: product.MinimalOrderQty,
			DateCode:        product.DateCode,
		})
	}

	return productsResponse, meta, nil
}
