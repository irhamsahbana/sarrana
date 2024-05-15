package productsrv

import (
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *ProductService) GetProductSuggestion(ctx context.Context, req *dto.ProductSuggestionRequest) ([]*dto.ProductSuggestionResponse, error) {
	var (
		suggestions = make([]*dto.ProductSuggestionResponse, 0)
	)

	products, err := s.repo.FindProductSuggestion(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ProductService-GetProductSugestion - Error while getting product suggestion")
		return nil, err
	}

	for _, product := range products {
		suggestions = append(suggestions, &dto.ProductSuggestionResponse{
			PartNumber:     product.PartNumber,
			SlugProduct:    product.SlugProduct,
			SlugPartNumber: product.SlugPartNumber,
		})
	}

	return suggestions, nil
}
