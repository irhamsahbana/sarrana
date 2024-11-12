package service

import (
	integration "codebase-app/internal/integration/stripe"
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"codebase-app/pkg/errmsg"
	storagemanager "codebase-app/pkg/storage-manager"

	"context"

	"github.com/rs/zerolog/log"
)

var _ ports.CommercialService = &commercialService{}

type commercialService struct {
	repo   ports.CommercialRepository
	stripe integration.StripeIntegrationContract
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

	err = s.repo.PublishEmailVerification(ctx, result.Email, result.Token)
	if err != nil {
		return err
	}

	return nil
}

func (s *commercialService) GetCommercialServices(ctx context.Context, req *entity.GetCommercialServicesReq) ([]entity.CommercialService, error) {
	return s.repo.GetCommercialServices(ctx, req)
}

func (s *commercialService) GetCommercialProfile(ctx context.Context, userId string) (entity.CommercialProfile, error) {
	return s.repo.GetCommercialProfile(ctx, userId)
}

func (s *commercialService) UpdateCommercialProfile(ctx context.Context, req *entity.UpdateCommProfileReq) error {
	if req.Img != "" {
		// get the current profile
		currProfile, err := s.repo.GetCommercialProfile(ctx, req.UserId)
		if err != nil {
			return err
		}

		// upload to digitalocena
		filename, fileurl, err := storagemanager.UploadBase64ToDOSpace(ctx, "commercials", req.Img, 250)
		if err != nil {
			req.RemoveImage()
			if err == storagemanager.ErrMaxFileSizeExceeded {
				log.Warn().Err(err).Any("payload", req).Msg("service::UpdateCommercialProfile - image size exceeds the maximum allowed limit")
				errCustom := errmsg.NewHttpErrors(400).Add("image", "image size exceeds the maximum allowed limit: 250KB.")
				return errCustom
			}
			log.Error().Err(err).Any("payload", req).Msg("service::UpdateCommercialProfile - failed to upload image to DOSpace")
			return err
		}

		req.ImgName = filename
		req.ImgUrl = fileurl

		// delete the current image
		if currProfile.ImgFIlename != nil {
			req.RemoveImage()
			err = storagemanager.DeleteFileFromDOSpace(ctx, *currProfile.ImgFIlename)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("service::UpdateCommercialProfile - failed to delete image from DOSpace")
				return err
			}
		}
	}

	return s.repo.UpdateCommercialProfile(ctx, req)
}

func (s *commercialService) CreateCommercialListing(ctx context.Context, req *entity.CreateCommListingReq) error {
	// upload to digitalocean
	filename, fileurl, err := storagemanager.UploadBase64ToDOSpace(ctx, "commercials/listings", req.Img, 250)
	if err != nil {
		if err == storagemanager.ErrMaxFileSizeExceeded {
			req.RemoveImage()
			log.Warn().Err(err).Any("payload", req).Msg("service::CreateCommercialListing - image size exceeds the maximum allowed limit")
			errCustom := errmsg.NewHttpErrors(400).Add("image", "image size exceeds the maximum allowed limit: 250KB.")
			return errCustom
		}
		log.Error().Err(err).Any("payload", req).Msg("service::CreateCommercialListing - failed to upload image to DOSpace")
		return err
	}

	req.ImgURL = fileurl
	req.ImgFilename = filename

	return s.repo.CreateCommercialListing(ctx, req)
}

func (s *commercialService) CreateCommercialService(ctx context.Context, req *entity.CreateCommServiceReq) error {
	return s.repo.CreateCommercialService(ctx, req)
}

func (s *commercialService) UpdateCommercialService(ctx context.Context, req *entity.UpdateCommercialServiceReq) error {
	return s.repo.UpdateCommercialService(ctx, req)
}

func (s *commercialService) GetCommercialListings(ctx context.Context, req *entity.GetCommercialListingsReq) (entity.GetCommercialListingsRes, error) {
	return s.repo.GetCommercialListings(ctx, req)
}

func (s *commercialService) GetCommercialListing(ctx context.Context, req *entity.GetCommercialListingReq) (entity.GetCommercialListingRes, error) {
	return s.repo.GetCommercialListing(ctx, req)
}

func (s *commercialService) TogglePublishCommListing(ctx context.Context, req *entity.ToggleCommListingPublishmentReq) (entity.ToggleCommListingPublishmentRes, error) {
	return s.repo.TogglePublishCommListing(ctx, req)
}

func (s *commercialService) DeleteCommercialListing(ctx context.Context, req *entity.DeleteCommListingReq) error {
	return s.repo.DeleteCommercialListing(ctx, req)
}

func (s *commercialService) UpdateAcceptanceStatus(ctx context.Context, req *entity.UpdateAcceptanceStatusReq) error {
	return s.repo.UpdateAcceptanceStatus(ctx, req)
}

func (s *commercialService) UpdateCommercialListing(ctx context.Context, req *entity.UpdateCommListingReq) error {
	if req.Image != "" {
		// get the current listing
		currListing, err := s.repo.GetCommercialListing(ctx, &entity.GetCommercialListingReq{Id: req.Id, UserId: req.UserId})
		if err != nil {
			return err
		}

		// upload to digitalocena
		filename, fileurl, err := storagemanager.UploadBase64ToDOSpace(ctx, "commercials/listings", req.Image, 250)
		if err != nil {
			req.RemoveImage()
			if err == storagemanager.ErrMaxFileSizeExceeded {
				log.Warn().Err(err).Any("payload", req).Msg("service::UpdateCommercialListing - image size exceeds the maximum allowed limit")
				errCustom := errmsg.NewHttpErrors(400).Add("image", "image size exceeds the maximum allowed limit: 250KB.")
				return errCustom
			}
			log.Error().Err(err).Any("payload", req).Msg("service::UpdateCommercialListing - failed to upload image to DOSpace")
			return err
		}

		req.Img = fileurl
		req.ImgFilename = filename

		// delete the current image
		if currListing.ImgFilename != nil {
			req.RemoveImage()
			err = storagemanager.DeleteFileFromDOSpace(ctx, *currListing.ImgFilename)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("service::UpdateCommercialListing - failed to delete image from DOSpace")
				return err
			}
		}
	}

	return s.repo.UpdateCommercialListing(ctx, req)
}

func (s *commercialService) GetCommercials(ctx context.Context, req *entity.GetCommercialsReq) (entity.GetCommercialsRes, error) {
	return s.repo.GetCommercials(ctx, req)
}

func (s *commercialService) GetCommercial(ctx context.Context, req *entity.GetCommercialReq) (entity.GetCommercialRes, error) {
	return s.repo.GetCommercial(ctx, req)
}
