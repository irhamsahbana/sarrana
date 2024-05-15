package productinquirysrv

import (
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *ProductInquiryService) AdminProductInquiryTakeAction(ctx context.Context, req *dto.AdminProductInquiryTakeActionRequest) error {
	err := s.repo.AdminProductInquiryTakeAction(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ProductInquiryService-AdminProductInquiryTakeAction unable to update product inquiry")
		return err
	}

	return nil
}
