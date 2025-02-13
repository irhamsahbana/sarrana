package service

import (
	"codebase-app/internal/module/user/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *userService) Me(ctx context.Context, req *dto.MeRequest) (dto.MeResponse, error) {
	var (
		response = dto.MeResponse{}
	)
	response.Client.Tags = make([]dto.Tags, 0)

	result, err := s.repo.Me(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::userService-Me Error in Me")
		return response, err
	}

	if req.Role == "client" {
		for _, tag := range result.Tags {
			response.Client.Tags = append(response.Client.Tags, dto.Tags{
				Id:    tag.Id,
				Title: tag.Title,
			})
		}
	}

	response.Client.Id = result.User.Id
	response.Client.CityId = result.CityId
	response.Client.ProvinceId = result.StateId
	response.Client.Fname = result.User.Fname
	response.Client.Lname = result.User.Lname
	response.Client.Email = result.User.Email
	response.Client.Dob = result.Detail.Dob
	response.Client.City = result.City
	response.Client.Province = result.State
	response.Client.Phone = result.Detail.Phone
	response.Client.PhoneVerifiedAt = result.Detail.PhoneVerifiedAt
	response.Client.Subscribe = result.Detail.Subscribe
	response.Client.About = result.Detail.About
	response.Client.ProfilePicURL = result.Detail.ProfilePicURL
	response.Client.EmailVerifiedAt = result.User.EmailVerifiedAt
	if result.Detail.Coordinates != nil {
		response.Client.Lat = result.Detail.Coordinates[1]
		response.Client.Lng = result.Detail.Coordinates[0]
	}
	response.Client.CreatedAt = result.User.CreatedAt

	response.Admin.Id = result.User.Id
	response.Admin.Fname = result.User.Fname
	response.Admin.Lname = result.User.Lname
	response.Admin.Email = result.User.Email
	response.Admin.ProfilePicURL = result.Detail.ProfilePicURL
	response.Admin.EmailVerifiedAt = result.User.EmailVerifiedAt
	response.Admin.CreatedAt = result.User.CreatedAt

	return response, nil
}
