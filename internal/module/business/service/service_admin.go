package service

import (
	integfcm "codebase-app/internal/integration/fcm"
	entityfcm "codebase-app/internal/integration/fcm/entity"
	"codebase-app/internal/module/business/entity"
	"codebase-app/internal/module/business/ports"
	"codebase-app/pkg/errmsg"
	storagemanager "codebase-app/pkg/storage-manager"

	"context"

	"github.com/rs/zerolog/log"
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

func (s adminService) UpdateListing(ctx context.Context, req *entity.UpdateListingReq) error {
	var (
		errCustom   = errmsg.NewHttpErrors(400)
		currListing entity.GetAdminListingResp
	)
	mymeType, err := storagemanager.CheckBase64SType(&req.Image)
	if err != nil {
		req.RemoveImage()
		log.Error().Err(err).Any("payload", req).Msg("service::UpdateListing - failed to check image type")
		errCustom.Add("image", "failed to check image type")
	}
	if req.Image != "" {
		allowedTypes := []string{"image/jpeg", "image/png"}
		IsAllowed := storagemanager.IsAllowedMimeType(allowedTypes, mymeType)
		if !IsAllowed {
			req.RemoveImage()
			log.Warn().Any("payload", req).Msg("service::UpdateListing - image type is not allowed. only jpeg and png are allowed")
			errCustom.Add("image", "image type is not allowed. only jpeg and png are allowed")
		}
	}

	err = storagemanager.CheckBase64Size(&req.Image, 1000)
	if err != nil {
		req.RemoveImage()
		log.Warn().Err(err).Any("payload", req).Msg("service::UpdateListing - image size exceeds the maximum allowed limit")
		errCustom.Add("image", "image size exceeds the maximum allowed limit: 250KB")
	}

	if errCustom.HasErrors() {
		req.RemoveImage()
		log.Warn().Err(errCustom).Any("payload", req).Msg("service::UpdateListing - invalid payload")
		return errCustom
	}

	if req.Image != "" {
		var err error

		// get the current listing
		currListing, err = s.repo.GetListing(ctx, &entity.GetAdminListingReq{Id: req.Id})
		if err != nil {
			return err
		}

		// upload to digitalocena
		filename, fileurl, err := storagemanager.UploadBase64ToDOSpace(ctx, "businesses/listings", &req.Image, 1000)
		if err != nil {
			req.RemoveImage()
			if err == storagemanager.ErrMaxFileSizeExceeded {
				log.Warn().Err(err).Any("payload", req).Msg("service::UpdateListing - image size exceeds the maximum allowed limit")
				errCustom := errmsg.NewHttpErrors(400).Add("image", "image size exceeds the maximum allowed limit: 250KB")
				return errCustom
			}
			log.Error().Err(err).Any("payload", req).Msg("service::UpdateListing - failed to upload image to DOSpace")
			return err
		}

		req.Img = fileurl
		req.ImgFilename = filename
	}

	err = s.repo.UpdateListing(ctx, req)
	if err != nil {
		req.RemoveImage()
		err = storagemanager.DeleteFileFromDOSpace(ctx, req.ImgFilename)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::UpdateListing - failed to delete image from DOSpace")
		}

		return err
	}

	if req.Image != "" {
		// delete the current image
		if currListing.ImgFilename != nil {
			req.RemoveImage()
			err = storagemanager.DeleteFileFromDOSpace(ctx, *currListing.ImgFilename)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("service::UpdateListing - failed to delete image from DOSpace")
			}
		}
	}

	return nil
}
