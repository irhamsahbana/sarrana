package service

import (
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg/types/event"
	"context"

	"codebase-app/pkg"

	"github.com/rs/zerolog/log"
)

func (s *userService) ForgotPassword(ctx context.Context, req *dto.ForgotPasswordRequest) error {
	var (
		eventPayload = event.ForgotPasswordEventPayload{}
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
