package productinquirysrv

import (
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *ProductInquiryService) AdminProductInquiryDetail(ctx context.Context, ProductInquiryUlid string) (*dto.AdminProductInquiryDetailResponse, error) {
	var (
		response = &dto.AdminProductInquiryDetailResponse{}
	)

	result, err := s.repo.AdminProductInquiryDetail(ctx, ProductInquiryUlid)
	if err != nil {
		log.Error().Err(err).Msg("service::ProductInquiryService-AdminProductInquiryDetail unable to get product inquiry detail")
		return nil, err
	}

	response.UserId = result.UserId
	response.FirstName = result.FirstName
	response.LastName = result.LastName
	response.Email = result.Email
	response.ProductUlid = result.ProductUlid
	response.PartNumber = result.PartNumber
	response.Manufacturer = result.Manufacturer
	response.Supplier = result.Supplier
	response.Description = result.Description
	response.AvailableQty = result.AvailableQty
	response.MinOrderQty = result.MinOrderQty
	response.DateCode = result.DateCode
	response.Packaging = result.Packaging
	response.Price = result.Price
	response.Quantity = result.Quantity
	response.Country = result.Country
	response.Phone = result.Phone
	response.Message = result.Message
	response.TargetPrice = result.TargetPrice
	response.ActionTaken = result.ActionTaken
	response.CreatedAt = result.CreatedAt
	response.UpdatedAt = result.UpdatedAt

	return response, nil
}
