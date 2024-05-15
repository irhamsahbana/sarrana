package authsrv

import (
	"codebase-app/internal/core/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *AuthService) UserDetail(ctx context.Context, id int64) (*dto.UserDetailResponse, error) {
	user, err := s.repo.FindById(ctx, id)
	if err != nil {
		log.Error().Err(err).Msg("service::AuthService-FindById - Error while getting user by id")
		return nil, err
	}

	return &dto.UserDetailResponse{
		Id:              user.Id,
		Ulid:            user.Ulid,
		Email:           user.Email,
		FirstName:       user.FirstName,
		LastName:        user.LastName,
		EmailVerifiedAt: user.EmailVerifiedAt,
	}, nil
}
