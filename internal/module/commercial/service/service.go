package service

import (
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"context"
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
	return s.repo.RegisterCommercial(ctx, req)
}

func (s *commercialService) GetCommercialServices(ctx context.Context) ([]entity.CommercialService, error) {
	return s.repo.GetCommercialServices(ctx)
}
