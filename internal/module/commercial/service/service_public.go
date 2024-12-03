package service

import (
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"context"
)

var _ ports.CommercialPublicService = &commercialPublicService{}

type commercialPublicService struct {
	repo ports.CommercialPublicRepository
}

func NewCommercialPublicService(repo ports.CommercialPublicRepository) *commercialPublicService {
	return &commercialPublicService{repo}
}

func (s *commercialPublicService) GetListings(ctx context.Context, req *entity.GetPublicListingsReq) (entity.GetPublicListingsRes, error) {
	return s.repo.GetListings(ctx, req)
}
