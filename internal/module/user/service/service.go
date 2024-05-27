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

func (s *userService) Me(ctx context.Context, req *dto.MeRequest) (dto.MeResponse, error) {
	var (
		response = dto.MeResponse{}
	)

	result, err := s.repo.Me(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-Me Error in Me")
		return response, err
	}

	response.Client.Id = result.User.Id
	response.Client.Fname = result.User.Fname
	response.Client.Lname = result.User.Lname
	response.Client.Email = result.User.Email
	response.Client.Dob = result.Detail.Dob
	response.Client.City = result.City
	response.Client.State = result.State
	response.Client.Phone = result.Detail.Phone
	response.Client.PhoneVerifiedAt = result.Detail.PhoneVerifiedAt
	response.Client.Subscribe = result.Detail.Subscribe
	response.Client.About = result.Detail.About
	response.Client.EmailVerifiedAt = result.User.EmailVerifiedAt
	response.Client.CreatedAt = result.User.CreatedAt

	response.Admin.Id = result.User.Id
	response.Admin.Fname = result.User.Fname
	response.Admin.Lname = result.User.Lname
	response.Admin.Email = result.User.Email
	response.Admin.EmailVerifiedAt = result.User.EmailVerifiedAt
	response.Admin.CreatedAt = result.User.CreatedAt

	return response, nil
}

func (s *userService) Register(ctx context.Context, req *dto.RegisterRequest) (dto.RegisterResponse, error) {
	var (
		response     = dto.RegisterResponse{}
		eventPayload = dto.EmailVerificationEventPayload{}
	)

	// hash password
	hashedPassword, err := pkg.HashPassword(req.Pass)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-Register Error in HashPassword")
		return response, err
	}
	req.Pass = hashedPassword

	result, err := s.repo.Register(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-Register Error in Register")
		return response, err
	}

	eventPayload.Email = result.User.Email
	eventPayload.Token = result.Token.Token

	err = s.repo.PublishEmailVerification(ctx, &eventPayload)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-Register Error in PublishEmailVerification")
		return response, err
	}

	response.Id = result.User.Id
	response.Fname = result.User.Fname
	response.Lname = result.User.Lname
	response.Email = result.User.Email
	response.Dob = *result.Detail.Dob
	response.Subscribe = result.Detail.Subscribe

	return response, nil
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

func (u *userService) UpdateInterest(ctx context.Context, req *dto.UpdateInterestRequest) error {
	err := u.repo.UpdateInterest(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateInterest Error in UpdateInterest")
		return err
	}

	return nil
}

func (u *userService) UpdateProfile(ctx context.Context, req *dto.UpdateProfileRequest) error {
	err := u.repo.UpdateProfile(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-UpdateProfile Error in UpdateProfile")
		return err
	}

	return nil
}
