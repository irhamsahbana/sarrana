package authsrv

import (
	"codebase-app/internal/core/dto"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"context"
	"net/http"

	"github.com/rs/zerolog/log"
)

func (s *AuthService) UpdatePassword(ctx context.Context, userId int64, req *dto.UpdatePasswordRequest) error {
	user, err := s.repo.FindById(ctx, userId)
	if err != nil {
		log.Error().Err(err).Msg("service::AuthService-UpdatePassword - Error while getting user by id")
		return err
	}

	if !pkg.ComparePassword(user.Password, req.CurrentPassword) {
		log.Error().Msg("service::AuthService-UpdatePassword - Current password is incorrect")
		return errmsg.NewHttpErrors(http.StatusNotFound, "current_password", "current password is incorrect.")
	}

	hashedPassword, err := pkg.HashPassword(req.NewPassword)
	if err != nil {
		log.Error().Err(err).Msg("repository::AuthRepository-UpdatePassword - Error while hashing password")
		return err
	}

	err = s.repo.UpdatePassword(ctx, userId, hashedPassword)
	if err != nil {
		log.Error().Err(err).Msg("service::AuthService-UpdatePassword - Error while updating password")
		return err
	}

	return nil
}
