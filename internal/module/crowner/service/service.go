package service

import (
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/internal/module/crowner/ports"
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"
)

type crownerService struct {
	repo ports.CrownerRepository
}

func NewCrownerService(repo ports.CrownerRepository) ports.CrownerService {
	return &crownerService{
		repo: repo,
	}
}

func (s *crownerService) CreatePubEvent(ctx context.Context, req *dto.CreatePubEventRequest) error {
	if req.Image != nil {
		uploadResult, err := s.repo.UploadFile(ctx, &dto.UploadFileRequest{File: req.Image})
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::crownerService-CreatePubEvent failed to upload file")
			return err
		}

		req.ImgUrl = &uploadResult.Url
		req.ImgFilename = &uploadResult.Filename
	}

	_, err := s.repo.CreatePubEvent(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-CreatePubEvent failed to create pub event")
		return err
	}

	return nil
}

func (s *crownerService) ListPubEvents(ctx context.Context, req *dto.ListPubEventRequest) (dto.ListPubEventResponse, error) {
	var (
		res = dto.ListPubEventResponse{}
	)

	res.Data = make([]dto.ListPubEvent, 0)

	result, err := s.repo.ListPubEvents(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-ListPubEvents failed to list pub events")
		return res, err
	}

	for _, data := range result.Data {
		var price string

		if data.Price == 0 {
			price = "Free event"
		} else {
			price = fmt.Sprintf("$%.2f", data.Price)
		}

		res.Data = append(res.Data, dto.ListPubEvent{
			Id:             data.Id,
			Title:          data.Title,
			CityId:         data.CityId,
			ProvinceId:     data.ProvinceId,
			TimezoneId:     data.TimezoneId,
			CommunityId:    data.CommunityId,
			City:           data.City,
			Province:       data.Province,
			TzId:           data.TzId,
			GmtOffset:      data.GmtOffset,
			CommunityName:  data.CommunityName,
			AcceptanceStat: domain.AcceptanceStatusString(data.AcceptanceStat),
			Datetime:       data.Datetime,
			IsVisible:      data.IsVisible,
			ImgUrl:         data.ImgUrl,
			CreatedAt:      data.CreatedAt,
			UpdatedAt:      data.UpdatedAt,
			Price:          price,
		})
	}

	res.Meta.Page = result.Page
	res.Meta.Paginate = result.Paginate
	res.Meta.TotalData = result.TotalData
	res.Meta.TotalPage = result.TotalPage

	return res, nil

}

func (s *crownerService) DetailEvent(ctx context.Context, req *dto.DetailPubEventRequest) (dto.DetailPubEventResponse, error) {
	var (
		res   = dto.DetailPubEventResponse{}
		price string
	)

	result, err := s.repo.DetailEvent(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-DetailEvent failed to get detail event")
		return res, err
	}

	if result.Price == 0 {
		price = "Free event"
	} else {
		price = fmt.Sprintf("$%.2f", result.Price)
	}

	res = dto.DetailPubEventResponse{
		Id:             result.Id,
		CityId:         result.CityId,
		ProvinceId:     result.ProvinceId,
		CommunityId:    result.CommunityId,
		Title:          result.Title,
		City:           result.City,
		Province:       result.Province,
		CommunityName:  result.CommunityName,
		Address:        result.Address,
		Lat:            result.Latitude,
		Long:           result.Longitude,
		About:          result.About,
		AcceptanceStat: domain.AcceptanceStatusString(result.AcceptanceStatus),
		IsVisible:      result.IsVisible,
		ImageUrl:       result.ImgURL,
		CreatedAt:      result.CreatedAt.Format(time.RFC3339),
		UpdatedAt:      result.UpdatedAt.Format(time.RFC3339),

		TimezoneId:  result.TimezoneId,
		TzId:        result.TzId,
		GmtOffset:   result.GmtOffset,
		Datetime:    result.DateTime.Format(time.RFC3339),
		RsvpCounter: result.RsvpCounter,
		IntCounter:  result.InterestCounter,
		Price:       price,
	}

	for _, tag := range result.Tags {
		res.Tags = append(res.Tags, dto.DetailPubEventTag{
			Id:    tag.Id,
			Title: tag.Title,
		})
	}

	return res, nil
}

func (s *crownerService) UpdateEventVisibility(ctx context.Context, req *dto.UpdatePubEventVisibilityRequest) error {
	err := s.repo.UpdateEventVisibility(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdateEventVisibility failed to update event visibility")
		return err
	}

	return nil
}

func (s *crownerService) UpdatePubEvent(ctx context.Context, req *dto.UpdatePubEventRequest) error {
	if req.Image != nil {
		detailReq := &dto.DetailPubEventRequest{
			UserId:  req.UserId,
			Role:    req.Role,
			EventId: req.EventId,
		}

		detailRes, err := s.repo.DetailEvent(ctx, detailReq)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdatePubEvent failed to get detail event")
			return err
		}

		if detailRes.ImgFilename != nil {
			err := s.repo.DeleteFile(ctx, &dto.DeleteFileRequest{FileName: *detailRes.ImgFilename})
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdatePubEvent failed to delete file")
				return err
			}
		}

		uploadResult, err := s.repo.UploadFile(ctx, &dto.UploadFileRequest{File: req.Image})
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdatePubEvent failed to upload file")
			return err
		}

		req.ImgUrl = &uploadResult.Url
		req.ImgFilename = &uploadResult.Filename
	}

	err := s.repo.UpdatePubEvent(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdatePubEvent failed to update pub event")
		return err
	}

	return nil
}

func (s *crownerService) DeleteEvent(ctx context.Context, req *dto.DeletePubEventRequest) error {
	err := s.repo.DeleteEvent(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-DeleteEvent failed to delete event")
		return err
	}

	return nil
}

func (s *crownerService) ListEventInterests(ctx context.Context, req *dto.ListPubEventInterestRequest) (dto.ListPubEventInterestsResponse, error) {
	var (
		res = dto.ListPubEventInterestsResponse{}
	)

	res.Data = make([]dto.ListPubEventInterests, 0)

	result, err := s.repo.ListEventInterests(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-ListEventInterests failed to list event interests")
		return res, err
	}

	for _, data := range result.Data {
		res.Data = append(res.Data, dto.ListPubEventInterests{
			UserId:        data.UserId,
			Email:         data.Email,
			Fname:         data.Fname,
			Lname:         data.Lname,
			ProfilePicUrl: data.ProfilePicUrl,
		})
	}

	res.Meta.Page = result.Page
	res.Meta.Paginate = result.Paginate
	res.Meta.TotalData = result.TotalData
	res.Meta.TotalPage = result.TotalPage

	return res, nil
}

func (s *crownerService) ListEventRsvps(ctx context.Context, req *dto.ListPubEventRsvpsRequest) (dto.ListPubEventRsvpsResponse, error) {
	var (
		res = dto.ListPubEventRsvpsResponse{}
	)

	res.Data = make([]dto.ListPubEventRsvps, 0)

	result, err := s.repo.ListEventRsvps(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-ListEventRsvps failed to list event rsvps")
		return res, err
	}

	for _, data := range result.Data {
		res.Data = append(res.Data, dto.ListPubEventRsvps{
			UserId:        data.UserId,
			Email:         data.Email,
			Fname:         data.Fname,
			Lname:         data.Lname,
			ProfilePicUrl: data.ProfilePicUrl,
		})
	}

	res.Meta.Page = result.Page
	res.Meta.Paginate = result.Paginate
	res.Meta.TotalData = result.TotalData
	res.Meta.TotalPage = result.TotalPage

	return res, nil
}
