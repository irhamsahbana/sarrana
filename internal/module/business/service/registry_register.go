package service

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	storagemanager "codebase-app/pkg/storage-manager"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *businessService) RegisterPersonal(ctx context.Context, req *entity.RegisterPersonalReq) error {
	result, err := s.repo.RegisterPersonal(ctx, req)
	if err != nil {
		return err
	}

	err = s.repo.PublishEmailVerification(ctx, result.Email, result.Token)
	if err != nil {
		return err
	}

	return nil
}

func (s *businessService) RegisterCompany(ctx context.Context, req *entity.RegisterCompanyReq) error {
	filename, fileurl, err := storagemanager.UploadBase64ToDOSpace(ctx, "businesses", &req.BusinessLicense, 5000)
	if err != nil {
		req.RemoveBusinessLicense()
		if err == storagemanager.ErrMaxFileSizeExceeded {
			log.Warn().Err(err).Any("payload", req).Msg("service::RegisterCompany - business license size exceeds the maximum allowed limit")
			errCustom := errmsg.NewHttpErrors(400).Add("business_license", "business license size exceeds the maximum allowed limit: 5MB")
			return errCustom
		}
		log.Error().Err(err).Any("payload", req).Msg("service::RegisterCompany - failed to upload business license to DOSpace")
		return err
	}
	req.BLFilename = filename
	req.BLURL = fileurl

	result, err := s.repo.RegisterCompany(ctx, req)
	if err != nil {
		return err
	}

	err = s.repo.PublishEmailVerification(ctx, result.Email, result.Token)
	if err != nil {
		return err
	}

	return nil
}

func (s *businessService) GetVerificationStatus(ctx context.Context, userId string) (entity.VerificationStatus, error) {
	return s.repo.IsBusinessVerified(ctx, userId)
}
