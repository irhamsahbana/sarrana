package authsrv

import (
	"context"

	"github.com/rs/zerolog/log"
)

func (s *AuthService) ResendEmailVerification(ctx context.Context, userId int64) error {
	user, token, err := s.repo.ResendEmailVerification(ctx, userId)
	if err != nil {
		log.Error().Err(err).Msg("service::AuthService-ResendEmailVerification - Error while getting user")
		return err
	}

	err = s.eventRepo.PublishEmailVerification(ctx, user, token)
	if err != nil {
		log.Error().Err(err).Msg("service::AuthService-ResendEmailVerification - Error while sending email verification")
		return err
	}

	return nil
}
