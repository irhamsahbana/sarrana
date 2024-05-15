package authsrv

import (
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *AuthService) ForgotPassword(ctx context.Context, req *dto.ForgotPasswordRequest) error {
	user, token, err := s.repo.SendForgotPassword(ctx, req.Email)
	if err != nil {
		log.Error().Err(err).Msg("service::AuthService-ForgotPassword - Error while getting user")
		return err
	}

	err = s.eventRepo.PublishPasswordReset(ctx, user, token)
	if err != nil {
		log.Error().Err(err).Msg("service::AuthService-ForgotPassword - Error while publishing password reset")
		return err
	}

	return nil
}
