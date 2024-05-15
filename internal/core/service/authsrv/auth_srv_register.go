package authsrv

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"net/http"

	"github.com/rs/zerolog/log"
)

func (s *AuthService) Register(ctx context.Context, req *dto.RegisterRequest) error {
	var (
		user *domain.User
	)

	user, _, err := s.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		errHttp, ok := err.(*errmsg.HttpError)
		if ok && errHttp.Code == http.StatusNotFound { // user not found
			user, token, err := s.repo.Register(ctx, req)
			if err != nil {
				log.Error().Err(err).Msg("service::AuthService-Register - Error while creating user")
				return err
			}

			err = s.eventRepo.PublishEmailVerification(ctx, user, token)
			if err != nil {
				log.Error().Err(err).Msg("service::AuthService-Register - Error while sending email verification")
				return err
			}
		} else {
			log.Error().Err(err).Msg("service::AuthService-Register - Error while finding user")
			return err
		}
	} else {
		if user.IsCreatedOnRFQ {
			token, err := s.repo.UpdateIsCreatedOnRFQ(ctx, req, user.Id, user.Ulid)
			if err != nil {
				log.Error().Err(err).Msg("service::AuthService-Register - Error while updating is_created on rfq")
				return err
			}

			err = s.eventRepo.PublishEmailVerification(ctx, user, token)
			if err != nil {
				log.Error().Err(err).Msg("service::AuthService-Register - Error while sending email verification")
				return err
			}
		} else {
			return errmsg.NewHttpErrors(http.StatusBadRequest, "email", "user already registered with this email.")
		}
	}

	return nil
}
