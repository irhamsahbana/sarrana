package service

import (
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/internal/module/crowner/ports"
	"context"

	"github.com/rs/zerolog/log"
)

type crownerService struct {
	repo ports.CrownerRepository
}

func NewCrownerService(repo ports.CrownerRepository) ports.CrownerService {
	return &crownerService{
		repo: repo,
	}
}

func (s *crownerService) UpdateVisibility(ctx context.Context, req *dto.UpdateVisibilityRequest) error {
	err := s.repo.UpdateVisibility(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdateVisibility failed to update event visibility")
		return err
	}

	return nil
}
