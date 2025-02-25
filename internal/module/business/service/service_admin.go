package service

import (
	integfcm "codebase-app/internal/integration/fcm"
	entityfcm "codebase-app/internal/integration/fcm/entity"
	"codebase-app/internal/module/business/entity"
	"codebase-app/internal/module/business/ports"

	"context"
)

var _ ports.AdminService = &adminService{}

type adminService struct {
	repo ports.AdminRepository
	fcm  integfcm.FCMContract
}

func NewAdminService(repo ports.AdminRepository, fcm integfcm.FCMContract) *adminService {
	return &adminService{repo: repo, fcm: fcm}
}

func (s adminService) CreateService(ctx context.Context, req *entity.CreateServiceReq) error {
	return s.repo.CreateService(ctx, req)
}

func (s adminService) UpdateService(ctx context.Context, req *entity.UpdateServiceReq) error {
	return s.repo.UpdateService(ctx, req)
}

func (s adminService) DeleteService(ctx context.Context, req *entity.DeleteServiceReq) error {
	return s.repo.DeleteService(ctx, req)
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

func (s adminService) CreateDocsRequest(ctx context.Context, req *entity.CreateAdminRegistryDocsRequest) error {
	if err := s.repo.CreateDocsRequest(ctx, req); err != nil {
		return err
	}

	s.fcm.SendNotifToUser(ctx, &entityfcm.NotifyUserRequest{
		NotifierUserId: req.UserId,
		NotifiedUserId: req.RegistryId,

		Title: "New Document Request",
		Body:  req.Msg,
	})

	return nil
}

func (s adminService) DeleteListing(ctx context.Context, req *entity.AdminDeleteListingReq) error {
	return s.repo.DeleteListing(ctx, req)
}

func (s adminService) DeleteRegistry(ctx context.Context, req *entity.AdminDeleteRegistryReq) error {
	return s.repo.DeleteRegistry(ctx, req)
}
