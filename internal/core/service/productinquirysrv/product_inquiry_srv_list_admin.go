package productinquirysrv

import (
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *ProductInquiryService) AdminProductInquiryList(ctx context.Context, req *dto.AdminProductInquiryListRequest) ([]*dto.AdminProductInquiryListResponse, *dto.Meta, error) {
	productInquiries, meta, err := s.repo.AdminProductInquiryList(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ProductInquiryService-AdminProductInquiryList unable to get product inquiries")
		return nil, nil, err
	}

	response := make([]*dto.AdminProductInquiryListResponse, 0)

	for _, pi := range productInquiries {
		response = append(response, &dto.AdminProductInquiryListResponse{
			Ulid:         pi.Ulid,
			UserId:       pi.UserId,
			ProductUlid:  pi.ProductUlid,
			FirstName:    pi.FirstName,
			LastName:     pi.LastName,
			Email:        pi.Email,
			PartNumber:   pi.PartNumber,
			Manufacturer: pi.Manufacturer,
			Supplier:     pi.Supplier,
			ActionTaken:  pi.ActionTaken,
			Country:      pi.Country,
			CreatedAt:    pi.CreatedAt,
		})
	}

	return response, meta, nil
}
