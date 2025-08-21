package service

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/internal/module/business/ports"
	"context"
)

var _ ports.BusinessPublicService = &businessPublicService{}

type businessPublicService struct {
	repo ports.BusinessPublicRepository
}

func NewBusinessPublicService(repo ports.BusinessPublicRepository) *businessPublicService {
	return &businessPublicService{repo}
}

func (s businessPublicService) GetRegistry(ctx context.Context, req *entity.GetPublicRegistryReq) (entity.GetPublicRegistryResp, error) {
	return s.repo.GetRegistry(ctx, req)
}

func (s businessPublicService) GetListings(ctx context.Context, req *entity.GetPublicListingsReq) (entity.GetPublicListingsResp, error) {
	return s.repo.GetListings(ctx, req)
}

func (s businessPublicService) GetListing(ctx context.Context, req *entity.GetPublicListingReq) (entity.GetPublicListingResp, error) {
	return s.repo.GetListing(ctx, req)
}

func (s businessPublicService) GetRelatedListings(ctx context.Context, req *entity.GetPublicRelatedListingsReq) (entity.GetPublicListingsResp, error) {
	return s.repo.GetRelatedListings(ctx, req)
}

func (s businessPublicService) GetSimillarListings(ctx context.Context, req *entity.GetPublicSimillarListingsReq) (entity.GetPublicSimillarListingsResp, error) {
	return s.repo.GetSimillarListings(ctx, req)
}
