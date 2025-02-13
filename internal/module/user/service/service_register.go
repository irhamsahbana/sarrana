package service

import (
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg"
	"codebase-app/pkg/types/event"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *userService) Register(ctx context.Context, req *dto.RegisterRequest) (dto.RegisterResponse, error) {
	var (
		response     = dto.RegisterResponse{}
		eventPayload = event.EmailVerificationEventPayload{}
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
