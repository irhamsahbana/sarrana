package service

import (
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg/types/event"
	"context"

	"github.com/rs/zerolog/log"
)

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
		eventPayload = event.EmailVerificationEventPayload{}
	)

	result, err := s.repo.ResendEmailVerification(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-ResendEmailVerification Error in ResendEmailVerification")
		return err
	}

	eventPayload.Email = result.Email
	eventPayload.Token = result.Token
	eventPayload.Mode = result.Mode

	err = s.repo.PublishEmailVerification(ctx, &eventPayload)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-ResendEmailVerification Error in PublishEmailVerification")
		return err
	}

	return nil
}
