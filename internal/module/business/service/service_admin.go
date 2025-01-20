package service

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/internal/module/business/ports"
	"context"
)

var _ ports.AdminService = &adminService{}

type adminService struct {
	repo ports.AdminRepository
}

func NewAdminService(repo ports.AdminRepository) *adminService {
	return &adminService{repo}
}

func (s adminService) CreateService(ctx context.Context, req *entity.CreateServiceReq) error {
	return s.repo.CreateService(ctx, req)
}

func (s adminService) UpdateService(ctx context.Context, req *entity.UpdateServiceReq) error {
	return s.repo.UpdateService(ctx, req)
}

func (s adminService) GetListings(ctx context.Context, req *entity.GetAdminListingsReq) (entity.GetAdminListingsResp, error) {
	return s.repo.GetListings(ctx, req)
}

func (s adminService) GetListing(ctx context.Context, req *entity.GetAdminListingReq) (entity.GetAdminListingResp, error) {
	return s.repo.GetListing(ctx, req)
}

func (s adminService) UpdateListingStatus(ctx context.Context, req *entity.UpdateListingStatusReq) error {
	return s.repo.UpdateListingStatus(ctx, req)
}

func (s adminService) GetRegistries(ctx context.Context, req *entity.GetAdminRegistriesReq) (entity.GetAdminRegistriesResp, error) {
	return s.repo.GetRegistries(ctx, req)
}

func (s adminService) GetRegistry(ctx context.Context, req *entity.GetAdminRegistryReq) (entity.GetAdminRegistryResp, error) {
	return s.repo.GetRegistry(ctx, req)
}

func (s adminService) UpdateRegistryAccStatus(ctx context.Context, req *entity.UpdateRegistryAccStatusReq) error {
	return s.repo.UpdateRegistryAccStatus(ctx, req)
}
