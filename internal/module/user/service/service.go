package service

import (
	"codebase-app/internal/module/user/dto"
	"codebase-app/internal/module/user/ports"
	"codebase-app/pkg"
	"codebase-app/pkg/jwthandler"
	"context"
	"time"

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

func (s *userService) Me(ctx context.Context, req *dto.MeRequest) (dto.MeResponse, error) {
	var (
		response = dto.MeResponse{}
	)

	result, err := s.repo.Me(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::userService-Me Error in Me")
		return response, err
	}

	response.Client.Id = result.User.Id
	response.Client.Fname = result.User.Fname
	response.Client.Lname = result.User.Lname
	response.Client.Email = result.User.Email
	response.Client.Dob = result.Detail.Dob
	response.Client.City = result.City
	response.Client.State = result.State
	response.Client.Phone = result.Detail.Phone
	response.Client.Subscribe = result.Detail.Subscribe
	response.Client.About = result.Detail.About
	response.Client.CreatedAt = result.User.CreatedAt

	response.Admin.Id = result.User.Id
	response.Admin.Fname = result.User.Fname
	response.Admin.Lname = result.User.Lname
	response.Admin.Email = result.User.Email
	response.Admin.EmailVerifiedAt = result.User.EmailVerifiedAt
	response.Admin.CreatedAt = result.User.CreatedAt

	return response, nil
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
	var (
		response = dto.LoginResponse{}
	)

	result, err := s.repo.Login(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::userService-Login Error in Login")
		return response, err
	}

	// set token to 1 day
	tokenExpiration := time.Now().UTC().Add(time.Hour * 24)

	// set token to 1 year
	if req.RememberMe {
		tokenExpiration = time.Now().UTC().Add(time.Hour * 24 * 365)
	}

	payload := jwthandler.CostumClaimsPayload{
		UserId:          result.User.Id,
		Role:            result.Role.Name,
		IsVerified:      result.User.EmailVerifiedAt != nil,
		TokenExpiration: tokenExpiration,
	}

	token, err := jwthandler.GenerateTokenString(payload)
	if err != nil {
		log.Error().Err(err).Msg("service::userService-Login Error in GenerateTokenString")
		return response, err
	}

	response.AccessToken = token
	response.Fname = result.User.Fname
	response.Lname = result.User.Lname
	response.Email = result.User.Email
	response.EmailVerifiedAt = result.User.EmailVerifiedAt
	response.CreatedAt = result.User.CreatedAt

	return response, nil
}

func (s *userService) VerifyEmail(ctx context.Context, req *dto.EmailVerificationRequest) (dto.EmailVerificationResponse, error) {
	var (
		response = dto.EmailVerificationResponse{}
	)

	err := s.repo.VerifyEmail(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::userService-VerifyEmail Error in VerifyEmail")
		return response, err
	}

	return response, nil
}

func (s *userService) ResendEmailVerification(ctx context.Context, req *dto.ResendEmailVerificationRequest) (dto.ResendEmailVerificationResponse, error) {
	panic("not implemented") // TODO: Implement
}
