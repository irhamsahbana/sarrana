package productinquirysrv

import (
	"codebase-app/internal/core/dto"
	"codebase-app/internal/core/event"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *ProductInquiryService) CreateProductInquiry(ctx context.Context, req *dto.ProductInquiryRequest) (*dto.ProductInquiryResponse, error) {
	productInquiry, product, user, err := s.repo.CreateProductInquiry(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ProductInquiryService-CreateProductInquiry unable to create product inquiry")
		return nil, err
	}

	response := &dto.ProductInquiryResponse{
		SlugProduct: product.SlugProduct,
		PartNumber:  productInquiry.PartNumber,
		Country:     productInquiry.Country,
		Quantity:    productInquiry.Quantity,
		Phone:       productInquiry.Phone,
		Message:     productInquiry.Message,
	}

	// Publish Inquiry Notification
	err = event.PublishInquiryNotification(req, user, product, productInquiry)
	if err != nil {
		log.Error().Err(err).Msg("service::ProductInquiryService-CreateProductInquiry unable to publish inquiry notification")
		return nil, err
	}

	return response, nil
}
