package service

import (
	"codebase-app/internal/module/user/dto"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/jwthandler"
	"context"
	"time"

	"github.com/rs/zerolog/log"
)

func (s *userService) Login(ctx context.Context, req *dto.LoginRequest) (dto.LoginResponse, error) {
	var (
		response = dto.LoginResponse{}
	)

	result, err := s.repo.Login(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-Login Error in Login")
		return response, err
	}

	if req.Role == "user" {
		if result.Role.Name != "client" {
			return response, errmsg.NewHttpErrors(400, errmsg.WithMessage("Invalid role"))
		}
	}

	if req.Role == "admin" { // admin and superadmin
		if result.Role.Name != "admin" && result.Role.Name != "superadmin" {
			return response, errmsg.NewHttpErrors(400, errmsg.WithMessage("Invalid role"))
		}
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
		log.Error().Err(err).Any("payload", req).Msg("service::userService-Login Error in GenerateTokenString")
		return response, err
	}

	response.AccessToken = token
	response.Id = result.User.Id
	response.Fname = result.User.Fname
	if req.Role == "business" {
		response.Fname = *result.Detail.FName
	}
	response.Lname = result.User.Lname
	response.Email = result.User.Email
	response.ProfilePicURL = result.Detail.ProfilePicURL
	response.Lat = result.Detail.Coordinates[1]
	response.Lng = result.Detail.Coordinates[0]
	if result.Detail.BusinessId != nil {
		response.BusinessId = result.Detail.BusinessId
	}
	if result.Detail.City != nil {
		response.City = *result.Detail.City
	} else {
		response.City = "Ottawa City"
	}
	if result.Detail.Province != nil {
		response.Province = *result.Detail.Province
	} else {
		response.Province = "Ottawa"
	}
	response.EmailVerifiedAt = result.User.EmailVerifiedAt
	response.CreatedAt = result.User.CreatedAt

	if req.FcmToken != nil {
		go func() {
			_ = s.fcm.SetUserToken(ctx, result.User.Id, *req.FcmToken)
		}()
	}

	return response, nil
}

func (s *userService) LoginWithSocial(ctx context.Context, req *dto.LoginSocialRequest) (dto.LoginResponse, error) {
	var (
		response = dto.LoginResponse{}
	)

	result, err := s.repo.LoginWithSocial(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-LoginWithSocial Error in LoginWithSocial")
		return response, err
	}

	// set token to 1 day
	tokenExpiration := time.Now().UTC().Add(time.Hour * 24)

	payload := jwthandler.CostumClaimsPayload{
		UserId:          result.User.Id,
		Role:            result.Role.Name,
		IsVerified:      result.User.EmailVerifiedAt != nil,
		TokenExpiration: tokenExpiration,
	}

	token, err := jwthandler.GenerateTokenString(payload)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-LoginWithSocial Error in GenerateTokenString")
		return response, err
	}

	response.AccessToken = token
	response.Fname = result.User.Fname
	response.Lname = result.User.Lname
	response.Email = result.User.Email
	response.EmailVerifiedAt = result.User.EmailVerifiedAt
	response.ProfilePicURL = result.Detail.ProfilePicURL
	response.CreatedAt = result.User.CreatedAt

	return response, nil
}
