package service

import (
	integfcm "codebase-app/internal/integration/fcm"
	"codebase-app/internal/module/user/dto"
	"codebase-app/internal/module/user/entity"
	"codebase-app/internal/module/user/ports"
	"codebase-app/pkg/types/event"
	"context"

	"github.com/rs/zerolog/log"
)

var _ ports.UserService = &userService{}

type userService struct {
	repo ports.UserRepository
	fcm  integfcm.FCMContract
}

func NewUserService(
	r ports.UserRepository,
	f integfcm.FCMContract,
) *userService {
	return &userService{
		repo: r,
		fcm:  f,
	}
}

func (s *userService) UserProfile(ctx context.Context, req *entity.UserProfileRequest) (entity.UserProfileResponse, error) {
	return s.repo.UserProfile(ctx, req)
}

func (s *userService) UpdatePhoneVerication(ctx context.Context, req *entity.VerifyPhoneReq) error {
	return s.repo.UpdatePhoneVerication(ctx, req)
}

func (s *userService) UpdateInterest(ctx context.Context, req *dto.UpdateInterestRequest) error {
	err := s.repo.UpdateInterest(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateInterest Error in UpdateInterest")
		return err
	}

	return nil
}

func (s *userService) UpdateProfile(ctx context.Context, req *dto.UpdateProfileRequest) error {
	err := s.repo.UpdateProfile(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateProfile Error in UpdateProfile")
		return err
	}

	return nil
}

func (s *userService) UpdateEmail(ctx context.Context, req *dto.UpdateEmailRequest) error {
	meResult, err := s.repo.Me(ctx, &dto.MeRequest{UserId: req.UserId, Role: req.Role})
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateEmail Error in Me")
		return err
	}

	if meResult.User.Email == req.Email {
		return nil
	}

	err = s.repo.UpdateEmail(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateEmail Error in UpdateEmail")
		return err
	}

	result, err := s.repo.ResendEmailVerification(ctx, &dto.ResendEmailVerificationRequest{UserId: req.UserId})
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateEmail Error in ResendEmailVerification")
		return err
	}

	emailVerifEvent := &event.EmailVerificationEventPayload{
		Email: result.Email,
		Token: result.Token,
	}

	if req.Role == "commercial" {
		emailVerifEvent.Mode = "commercial"
	}

	err = s.repo.PublishEmailVerification(ctx, emailVerifEvent)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateEmail Error in PublishEmailVerification")
		return err
	}

	return nil
}

func (s *userService) UpdatePhoneNumber(ctx context.Context, req *dto.UpdatePhoneRequest) error {
	var (
		oldPhone string
		phone    = req.Phone
	)
	meResult, err := s.repo.Me(ctx, &dto.MeRequest{UserId: req.UserId, Role: req.Role})
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdatePhoneNumber Error in Me")
		return err
	}

	if meResult.Detail.Phone != nil {
		oldPhone = *meResult.Detail.Phone
	}

	if oldPhone == phone {
		return nil
	}

	err = s.repo.UpdatePhoneNumber(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdatePhoneNumber Error in UpdatePhoneNumber")
		return err
	}

	return nil
}

func (s *userService) UpdateBusinessPhoneNumber(ctx context.Context, req *dto.UpdatePhoneRequest) error {
	return s.repo.UpdateBusinessPhoneNumber(ctx, req)
}

func (s *userService) DeleteBusinessPhoneNumber(ctx context.Context, req *dto.DeletePhoneRequest) error {
	return s.repo.DeleteBusinessPhoneNumber(ctx, req)
}

func (s *userService) UpdateProfilePicture(ctx context.Context, req *dto.UpdateProfilePicRequest) (dto.UpdateProfilePicResponse, error) {
	var (
		res dto.UpdateProfilePicResponse
	)

	// get user detail
	meResult, err := s.repo.Me(ctx, &dto.MeRequest{UserId: req.UserId, Role: req.Role})
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateProfilePicture Error in Me")
		return res, err
	}

	if meResult.Detail.ProfilePicName != nil { // delete old profile picture
		err = s.repo.DeleteFile(ctx, &dto.DeleteFileRequest{FileName: *meResult.Detail.ProfilePicName})
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateProfilePicture Error in DeleteFile")
			return res, err
		}
	}

	// update profile picture
	uploadReq := dto.UploadFileRequest{}
	uploadReq.File = req.ProfilePic

	uploadResult, err := s.repo.UploadFile(ctx, &uploadReq)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateProfilePicture Error in UploadFile")
		return res, err
	}

	req.ProfilePicURL = &uploadResult.Url
	req.ProfilePicName = &uploadResult.Filename
	res.URL = uploadResult.Url

	err = s.repo.UpdateProfilePicture(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateProfilePicture Error in UpdateProfilePicture")
		return res, err
	}

	return res, nil
}
