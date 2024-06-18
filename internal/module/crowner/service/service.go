package service

import (
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/internal/module/crowner/ports"
	"codebase-app/pkg/errmsg"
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

func (s *crownerService) CreateEvent(ctx context.Context, req *dto.CreateEventRequest) error {
	if req.Image != nil {
		uploadResult, err := s.repo.UploadFile(ctx, &dto.UploadFileRequest{File: req.Image})
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::crownerService-CreatePubEvent failed to upload file")
			return err
		}

		req.ImgUrl = &uploadResult.Url
		req.ImgFilename = &uploadResult.Filename
	}

	_, err := s.repo.CreateEvent(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-CreatePubEvent failed to create event")
		return err
	}

	return nil
}

func (s *crownerService) ListEvents(ctx context.Context, req *dto.ListEventRequest) (dto.ListEventResponse, error) {
	var (
		res = dto.ListEventResponse{}
	)

	res.Data = make([]dto.ListEvent, 0)

	result, err := s.repo.ListEvents(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-ListPubEvents failed to list events")
		return res, err
	}

	for _, data := range result.Data {
		var price string

		if data.Price == 0 {
			price = "Free event"
		} else {
			price = fmt.Sprintf("$%.2f", data.Price)
		}

		res.Data = append(res.Data, dto.ListEvent{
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
			Datetime:       data.Datetime.Format(time.DateTime),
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

func (s *crownerService) DetailEvent(ctx context.Context, req *dto.DetailEventRequest) (dto.DetailEventResponse, error) {
	var (
		res           = dto.DetailEventResponse{}
		formatedPrice string
	)

	result, err := s.repo.DetailEvent(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-DetailEvent failed to get detail event")
		return res, err
	}

	if result.Price == 0 {
		formatedPrice = "Free event"
	} else {
		formatedPrice = fmt.Sprintf("$%.2f", result.Price)
	}

	res = dto.DetailEventResponse{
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
		CreatedAt:      result.CreatedAt,
		UpdatedAt:      result.UpdatedAt,

		TimezoneId:    result.TimezoneId,
		TzId:          result.TzId,
		GmtOffset:     result.GmtOffset,
		Datetime:      result.DateTime.Format(time.DateTime),
		RsvpCounter:   result.RsvpCounter,
		IntCounter:    result.InterestCounter,
		Price:         result.Price,
		PriceFormated: formatedPrice,
	}

	for _, tag := range result.Tags {
		res.Tags = append(res.Tags, dto.DetailPubEventTag{
			Id:    tag.Id,
			Title: tag.Title,
		})
	}

	return res, nil
}

func (s *crownerService) UpdateVisibility(ctx context.Context, req *dto.UpdateVisibilityRequest) error {
	err := s.repo.UpdateVisibility(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdateVisibility failed to update event visibility")
		return err
	}

	return nil
}

func (s *crownerService) UpdateEvent(ctx context.Context, req *dto.UpdateEventRequest) error {
	detailReq := &dto.DetailEventRequest{
		UserId:  req.UserId,
		Role:    req.Role,
		EventId: req.EventId,
	}

	detailRes, err := s.EventAuthorized(ctx, detailReq)
	if err != nil {
		return err
	}

	if req.Image != nil {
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

	err = s.repo.UpdateEvent(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdatePubEvent failed to update event")
		return err
	}

	return nil
}

func (s *crownerService) DeleteEvent(ctx context.Context, req *dto.DeleteEventRequest) error {
	_, err := s.EventAuthorized(ctx, &dto.DetailEventRequest{UserId: req.UserId, Role: req.Role, EventId: req.EventId})
	if err != nil {
		return err
	}

	err = s.repo.DeleteEvent(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-DeleteEvent failed to delete event")
		return err
	}

	return nil
}

func (s *crownerService) ListEventInterests(ctx context.Context, req *dto.ListEventInterestRequest) (dto.ListEventInterestsResponse, error) {
	var (
		res = dto.ListEventInterestsResponse{}
	)

	res.Data = make([]dto.ListEventInterests, 0)

	result, err := s.repo.ListEventInterests(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-ListEventInterests failed to list event interests")
		return res, err
	}

	for _, data := range result.Data {
		res.Data = append(res.Data, dto.ListEventInterests{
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

func (s *crownerService) ListEventRsvps(ctx context.Context, req *dto.ListEventRsvpsRequest) (dto.ListEventRsvpsResponse, error) {
	var (
		res = dto.ListEventRsvpsResponse{}
	)

	res.Data = make([]dto.ListEventRsvps, 0)

	result, err := s.repo.ListEventRsvps(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-ListEventRsvps failed to list event rsvps")
		return res, err
	}

	for _, data := range result.Data {
		res.Data = append(res.Data, dto.ListEventRsvps{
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

func (s *crownerService) CreateCommunityTutor(ctx context.Context, req *dto.CreateCommunityTutorRequest) error {
	if req.Image != nil {
		uploadResult, err := s.repo.UploadFile(ctx, &dto.UploadFileRequest{File: req.Image})
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::crownerService-CreateCommunityTutor failed to upload file")
			return err
		}

		req.ImgUrl = &uploadResult.Url
		req.ImgFilename = &uploadResult.Filename
	}

	err := s.repo.CreateCommunityTutor(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-CreateCommunityTutor failed to create community tutor")
		return err
	}

	return nil
}

func (s *crownerService) UpdateCommunityTutor(ctx context.Context, req *dto.UpdateCommunityTutorRequest) error {
	panic("TODO: Implement")
}

func (s *crownerService) DeleteCommunityTutor(ctx context.Context, req *dto.DeleteCommunityTutorRequest) error {
	panic("TODO: Implement")
}

func (s *crownerService) DetailCommunityTutor(ctx context.Context, req *dto.DetailCommunityTutorRequest) (dto.DetailCommunityTutorResponse, error) {
	panic("TODO: Implement")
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
		res.Data = append(res.Data, dto.ListCommunityTutor{
			Id:             data.Id,
			CityId:         data.CityId,
			ProvinceId:     data.ProvinceId,
			City:           data.City,
			Province:       data.Province,
			Title:          data.Title,
			AcceptanceStat: domain.AcceptanceStatusString(int(data.AcceptanceStat)),
			IsVisible:      data.IsVisible,
			ImgUrl:         data.ImgUrl,
			CreatedAt:      data.CreatedAt,
			UpdatedAt:      data.UpdatedAt,
		})
	}

	res.Meta.Page = result.Page
	res.Meta.Paginate = result.Paginate
	res.Meta.TotalData = result.TotalData
	res.Meta.TotalPage = result.TotalPage

	return res, nil
}

func (s *crownerService) ListCommunityTutorInterests(ctx context.Context, req *dto.ListCommunityTutorInterestsRequest) (dto.ListCommunityTutorInterestsResponse, error) {
	panic("TODO: Implement")
}

// helper function to check if user is authorized to update/delete event
func (s *crownerService) EventAuthorized(ctx context.Context, req *dto.DetailEventRequest) (domain.DetailEventResult, error) {
	result, err := s.repo.DetailEvent(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-EventAuthorized failed to get detail event")
		return result, err
	}

	if result.UserId != req.UserId && req.Role != "superadmin" && req.Role != "admin" {
		log.Warn().Any("payload", req).Msg("service::crownerService-EventAuthorized user not authorized to update event")
		return result, errmsg.NewHttpErrors(403, "id", "user not authorized to modify event.")
	}

	return result, nil
}
