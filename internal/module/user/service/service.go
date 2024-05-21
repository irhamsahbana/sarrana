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

func (s *userService) Register(ctx context.Context, req *dto.RegisterRequest) (dto.RegisterResponse, error) {
	var (
		response     = dto.RegisterResponse{}
		eventPayload = dto.EmailVerificationEventPayload{}
	)

	// hash password
	hashedPassword, err := pkg.HashPassword(req.Pass)
	if err != nil {
		log.Error().Err(err).Msg("service::userService-Register Error in HashPassword")
		return response, err
	}
	req.Pass = hashedPassword

	result, err := s.repo.Register(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::userService-Register Error in Register")
		return response, err
	}

	eventPayload.Email = result.User.Email
	eventPayload.Token = result.Token.Token

	err = s.repo.PublishEmailVerification(ctx, &eventPayload)
	if err != nil {
		log.Error().Err(err).Msg("service::userService-Register Error in PublishEmailVerification")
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

func (s *userService) Login(ctx context.Context, req *dto.LoginRequest) (dto.LoginResponse, error) {
	panic("not implemented") // TODO: Implement
}

func (s *userService) VerifyEmail(ctx context.Context, req *dto.EmailVerificationRequest) (dto.EmailVerificationResponse, error) {
	panic("not implemented") // TODO: Implement
}

func (s *userService) ResendEmailVerification(ctx context.Context, req *dto.ResendEmailVerificationRequest) (dto.ResendEmailVerificationResponse, error) {
	panic("not implemented") // TODO: Implement
}
