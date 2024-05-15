package productinquirysrv

import (
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *ProductInquiryService) GetHotProducts(ctx context.Context, req *dto.HotProductInquiryRequest) ([]*dto.HotProductInquiryResponse, error) {
	products, err := s.repo.GetHotProducts(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ProductInquiryService-GetHotProducts unable to get hot products")
		return nil, err
	}

	response := make([]*dto.HotProductInquiryResponse, 0)

	for _, product := range products {
		response = append(response, &dto.HotProductInquiryResponse{
			PartNumber:     product.PartNumber,
			SlugProduct:    product.SlugProduct,
			SlugPartNumber: product.SlugPartNumber,
		})
	}

	return response, nil
}
