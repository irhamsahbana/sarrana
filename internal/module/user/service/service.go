package service

import (
	"codebase-app/internal/module/user/dto"
	"codebase-app/internal/module/user/ports"
	"codebase-app/pkg"
	"context"

	"github.com/rs/zerolog/log"
)

type userService struct {
	repo ports.UserRepository
}

func NewUserService(r ports.UserRepository) ports.UserService {
	return &userService{
		repo: r,
	}
}

func (s *userService) VerifyEmail(ctx context.Context, req *dto.EmailVerificationRequest) (dto.EmailVerificationResponse, error) {
	var (
		response = dto.EmailVerificationResponse{}
	)

	err := s.repo.VerifyEmail(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-VerifyEmail Error in VerifyEmail")
		return response, err
	}

	return response, nil
}

func (s *userService) ResendEmailVerification(ctx context.Context, req *dto.ResendEmailVerificationRequest) error {
	var (
		eventPayload = dto.EmailVerificationEventPayload{}
	)

	result, err := s.repo.ResendEmailVerification(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-ResendEmailVerification Error in ResendEmailVerification")
		return err
	}

	eventPayload.Email = result.Email
	eventPayload.Token = result.Token

	err = s.repo.PublishEmailVerification(ctx, &eventPayload)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-ResendEmailVerification Error in PublishEmailVerification")
		return err
	}

	return nil
}

func (s *userService) ForgotPassword(ctx context.Context, req *dto.ForgotPasswordRequest) error {
	var (
		eventPayload = dto.ForgotPasswordEventPayload{}
	)

	result, err := s.repo.ForgotPassword(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-ForgotPassword Error in ForgotPassword")
		return err
	}

	if result.Email == "" && result.Token == "" {
		return nil
	}

	eventPayload.Email = result.Email
	eventPayload.Role = result.Role
	eventPayload.Token = result.Token

	err = s.repo.PublishForgotPassword(ctx, &eventPayload)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-ForgotPassword Error in PublishForgotPassword")
		return err
	}

	return nil
}

func (s *userService) ValidateResetPasswordToken(ctx context.Context, req *dto.ValidateResetPasswordTokenRequest) error {
	err := s.repo.ValidateResetPasswordToken(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-ValidateResetPasswordToken Error in ValidateResetPasswordToken")
		return err
	}

	return nil
}

func (s *userService) ResetPassword(ctx context.Context, req *dto.ResetPasswordRequest) error {
	hashedPassword, err := pkg.HashPassword(req.Pass)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-ResetPassword Error in HashPassword")
		return err
	}

	req.Pass = hashedPassword

	err = s.repo.ResetPassword(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-ResetPassword Error in ResetPassword")
		return err
	}

	return nil
}

func (s *userService) UpdatePassword(ctx context.Context, req *dto.UpdatePasswordRequest) error {
	hashedPassword, err := pkg.HashPassword(req.NewPass)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdatePassword Error in HashPassword")
		return err
	}

	req.NewPass = hashedPassword

	err = s.repo.UpdatePassword(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdatePassword Error in UpdatePassword")
		return err
	}

	return nil
}

func (r *userService) UpdateInterest(ctx context.Context, req *dto.UpdateInterestRequest) error {
	err := r.repo.UpdateInterest(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateInterest Error in UpdateInterest")
		return err
	}

	return nil
}

func (r *userService) UpdateProfile(ctx context.Context, req *dto.UpdateProfileRequest) error {
	err := r.repo.UpdateProfile(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateProfile Error in UpdateProfile")
		return err
	}

	return nil
}

func (r *userService) UpdateEmail(ctx context.Context, req *dto.UpdateEmailRequest) error {
	meResult, err := r.repo.Me(ctx, &dto.MeRequest{UserId: req.UserId, Role: req.Role})
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateEmail Error in Me")
		return err
	}

	if meResult.User.Email == req.Email {
		return nil
	}

	err = r.repo.UpdateEmail(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateEmail Error in UpdateEmail")
		return err
	}

	result, err := r.repo.ResendEmailVerification(ctx, &dto.ResendEmailVerificationRequest{UserId: req.UserId})
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateEmail Error in ResendEmailVerification")
		return err
	}

	err = r.repo.PublishEmailVerification(ctx, &dto.EmailVerificationEventPayload{Email: result.Email, Token: result.Token})
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateEmail Error in PublishEmailVerification")
		return err
	}

	return nil
}

func (r *userService) UpdatePhoneNumber(ctx context.Context, req *dto.UpdatePhoneRequest) error {
	var (
		oldPhone string
		phone    = req.Phone
	)
	meResult, err := r.repo.Me(ctx, &dto.MeRequest{UserId: req.UserId, Role: req.Role})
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

	err = r.repo.UpdatePhoneNumber(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdatePhoneNumber Error in UpdatePhoneNumber")
		return err
	}

	return nil
}
