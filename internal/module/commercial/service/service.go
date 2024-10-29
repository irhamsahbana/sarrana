package service

import (
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"context"

	"github.com/rs/zerolog/log"
)

var _ ports.CommercialService = &commercialService{}

type commercialService struct {
	repo ports.CommercialRepository
}

func NewCommercialService(repo ports.CommercialRepository) *commercialService {
	return &commercialService{
		repo: repo,
	}
}

func (s *commercialService) RegisterCommercial(ctx context.Context, req *entity.RegisterCommercialReq) error {
	result, err := s.repo.RegisterCommercial(ctx, req)
	if err != nil {
		return err
	}

	log.Info().Any("result", result).Msg("service::RegisterCommercial - Successfully registered commercial")

	err = s.repo.PublishEmailVerification(ctx, result.Email, result.Token)
	if err != nil {
		return err
	}

	return nil
}

func (s *commercialService) GetCommercialServices(ctx context.Context) ([]entity.CommercialService, error) {
	return s.repo.GetCommercialServices(ctx)
}
