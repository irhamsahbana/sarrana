package authsrv

import (
	"codebase-app/internal/core/dto"
	"codebase-app/internal/core/event"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *AuthService) UpdateProfile(ctx context.Context, userId int64, req *dto.UpdateProfileRequest) error {
	var (
		isEmailDifferent = false
	)

	user, err := s.repo.FindById(ctx, userId)
	if err != nil {
		log.Error().Err(err).Msg("service::AuthService-UpdatePassword - Error while getting user by id")
		return err
	}

	if user.Email != req.Email {
		isEmailDifferent = true
	}

	err = s.repo.UpdateProfile(ctx, userId, isEmailDifferent, req)
	if err != nil {
		log.Error().Err(err).Msg("service::AuthService-UpdateProfile - Error while updating profile")
		return err
	}

	if isEmailDifferent {
		user, token, err := s.repo.ResendEmailVerification(ctx, userId)
		if err != nil {
			log.Error().Err(err).Msg("service::AuthService-ResendEmailVerification - Error while getting user")
			return err
		}

		err = event.PublishEmailVerification(user, token)
		if err != nil {
			log.Error().Err(err).Msg("service::AuthService-ResendEmailVerification - Error while sending email verification")
			return err
		}
	}

	return nil
}
