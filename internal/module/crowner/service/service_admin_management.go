package service

import (
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *crownerService) UpdateAcceptanceStatus(ctx context.Context, req *dto.UpdateAcceptanceStatusRequest) error {
	err := s.repo.UpdateAcceptanceStatus(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdateAcceptanceStatus failed to update event acceptance status")
		return err
	}

	return nil
}
