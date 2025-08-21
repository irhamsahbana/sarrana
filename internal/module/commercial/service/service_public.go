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

func (s *commercialPublicService) GetListing(ctx context.Context, req *entity.GetPublicListingReq) (entity.GetPublicListingRes, error) {
	return s.repo.GetListing(ctx, req)
}

func (s *commercialPublicService) GetSearch(ctx context.Context, req *entity.GetPublicSearchReq) ([]entity.GetPublicSearchResp, error) {
	return s.repo.GetSearch(ctx, req)
}
