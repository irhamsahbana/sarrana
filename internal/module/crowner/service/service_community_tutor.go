package service

import (
	"codebase-app/internal/integration/digitaloceanspace/entity"
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/pkg/errmsg"
	"context"
	"fmt"

	"github.com/rs/zerolog/log"
)

func (s *crownerService) CreateCommunityTutor(ctx context.Context, req *dto.CreateCommunityTutorRequest) error {
	if req.Image != nil {
		uploadResult, err := s.storage.UploadFile(ctx, &entity.UploadFileRequest{File: req.Image})
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::crownerService-CreateCommunityTutor failed to upload file")
			return err
		}

		req.ImgUrl = &uploadResult.Url
		req.ImgFilename = &uploadResult.FileName
	}

	err := s.repo.CreateCommunityTutor(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-CreateCommunityTutor failed to create community tutor")
		return err
	}

	return nil
}

func (s *crownerService) UpdateCommunityTutor(ctx context.Context, req *dto.UpdateCommunityTutorRequest) error {
	reqDetail := &dto.DetailCommunityTutorRequest{
		Id:     req.Id,
		UserId: req.UserId,
		Role:   req.Role,
	}

	_, err := s.AuthorizedCommunityTutor(ctx, reqDetail)
	if err != nil {
		return err
	}

	if req.Image != nil {
		uploadResult, err := s.storage.UploadFile(ctx, &entity.UploadFileRequest{File: req.Image})
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdateCommunityTutor failed to upload file")
			return err
		}

		req.ImgUrl = &uploadResult.Url
		req.ImgFilename = &uploadResult.FileName
	}

	err = s.repo.UpdateCommunityTutor(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdateCommunityTutor failed to update community tutor")
		return err
	}

	return nil
}

func (s *crownerService) DeleteCommunityTutor(ctx context.Context, req *dto.DeleteCommunityTutorRequest) error {
	reqDetail := &dto.DetailCommunityTutorRequest{
		Id:     req.Id,
		UserId: req.UserId,
		Role:   req.Role,
	}

	_, err := s.AuthorizedCommunityTutor(ctx, reqDetail)
	if err != nil {
		return err
	}

	return s.repo.DeleteCommunityTutor(ctx, req)
}

func (s *crownerService) DetailCommunityTutor(ctx context.Context, req *dto.DetailCommunityTutorRequest) (dto.DetailCommunityTutorResponse, error) {
	var (
		res                 = dto.DetailCommunityTutorResponse{}
		hourlyRateFormatted string
	)
	res.Tags = make([]dto.CrownerTag, 0)

	result, err := s.repo.DetailCommunityTutor(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-DetailCommunityTutor failed to detail community tutor")
		return res, err
	}

	if result.HourlyRate > 0 {
		hourlyRateFormatted = fmt.Sprintf("$%.2f", result.HourlyRate)
	} else {
		hourlyRateFormatted = "Free Tutor"
	}

	res.Id = result.Id
	res.UserId = result.UserId
	res.CityId = result.CityId
	res.ProvinceId = result.ProvinceId
	res.City = result.City
	res.Province = result.Province
	res.Title = result.Title
	res.Address = result.Address
	res.Lat = result.Lat
	res.Long = result.Long
	res.AcceptanceStat = domain.AcceptanceStatusString(int(result.AcceptanceStat))
	res.IsVisible = result.IsVisible
	res.About = result.About
	res.ImgUrl = result.ImgUrl
	res.HourlyRate = result.HourlyRate
	res.HourlyRateFormatted = hourlyRateFormatted
	res.InterestCount = result.InterestCount
	res.CreatedAt = result.CreatedAt
	res.UpdatedAt = result.UpdatedAt

	for _, tag := range result.Tags {
		res.Tags = append(res.Tags, dto.CrownerTag{
			Id:    tag.Id,
			Title: tag.Title,
		})
	}

	return res, nil
}

func (s *crownerService) ListCommunityTutors(ctx context.Context, req *dto.ListCommunityTutorRequest) (dto.ListCommunityTutorResponse, error) {
	var (
		res = dto.ListCommunityTutorResponse{}
	)
	res.Data = make([]dto.ListCommunityTutor, 0)

	result, err := s.repo.ListCommunityTutors(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-ListCommunityTutors failed to list community tutors")
		return res, err
	}

	for _, data := range result.Data {
		var hourlyRateFormatted string = "Free Tutor"
		if data.HourlyRate > 0 {
			hourlyRateFormatted = fmt.Sprintf("$%.2f", data.HourlyRate)
		}

		res.Data = append(res.Data, dto.ListCommunityTutor{
			Id:                  data.Id,
			CityId:              data.CityId,
			ProvinceId:          data.ProvinceId,
			City:                data.City,
			Province:            data.Province,
			Title:               data.Title,
			AcceptanceStat:      domain.AcceptanceStatusString(int(data.AcceptanceStat)),
			IsVisible:           data.IsVisible,
			ImgUrl:              data.ImgUrl,
			HourlyRate:          data.HourlyRate,
			HourlyRateFormatted: hourlyRateFormatted,
			CreatedAt:           data.CreatedAt,
			UpdatedAt:           data.UpdatedAt,
		})
	}

	res.Meta.Page = result.Page
	res.Meta.Paginate = result.Paginate
	res.Meta.TotalData = result.TotalData
	res.Meta.TotalPage = result.TotalPage

	return res, nil
}

func (s *crownerService) ListCommunityTutorInterests(ctx context.Context, req *dto.ListCommunityTutorInterestsRequest) (dto.ListCommunityTutorInterestsResponse, error) {
	res := dto.ListCommunityTutorInterestsResponse{}
	res.Data = make([]dto.ListCommunityTutorInterests, 0)

	reqDetail := &dto.DetailCommunityTutorRequest{
		UserId: req.UserId,
		Role:   req.Role,
		Id:     req.Id,
	}

	_, err := s.AuthorizedCommunityTutor(ctx, reqDetail)
	if err != nil {
		return res, err
	}

	result, err := s.repo.ListCommunityTutorInterests(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-ListCommunityTutorInterests failed to list community tutor interests")
		return res, err
	}

	for _, data := range result.Data {
		res.Data = append(res.Data, dto.ListCommunityTutorInterests{
			UserId:        data.UserId,
			Email:         data.Email,
			Fname:         data.Fname,
			Lname:         data.Lname,
			ProfilePicUrl: data.ProfilePicUrl,
		})
	}

	res.Meta.Page = result.Page
	res.Meta.Paginate = result.Paginate
	res.Meta.TotalPage = result.TotalPage
	res.Meta.TotalData = result.TotalData

	return res, nil
}

func (s *crownerService) AuthorizedCommunityTutor(ctx context.Context, req *dto.DetailCommunityTutorRequest) (domain.DetailCommunityTutorResult, error) {
	result, err := s.repo.DetailCommunityTutor(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-AuthorizedCommunityTutor failed to authorized community tutor")
		return result, err
	}

	if result.UserId != req.UserId && req.Role != "superadmin" && req.Role != "admin" {
		log.Warn().Any("payload", req).Msg("service::crownerService-AuthorizedCommunityTutor unauthorized")
		return result, errmsg.NewHttpErrors(403, errmsg.WithMessage("User not authorized to modify community tutor"))
	}

	return result, nil
}
