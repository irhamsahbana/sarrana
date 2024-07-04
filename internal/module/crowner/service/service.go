package service

import (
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

func (s *crownerService) UpdateVisibility(ctx context.Context, req *dto.UpdateVisibilityRequest) error {
	err := s.repo.UpdateVisibility(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdateVisibility failed to update event visibility")
		return err
	}

	return nil
}

func (s *crownerService) ListPublicEvents(ctx context.Context, req *dto.ListPublicEventRequest) (dto.ListEventPublicResponse, error) {
	var (
		res        = dto.ListEventPublicResponse{}
		crownerIds = make([]string, 0)
	)
	res.Data = make([]dto.ListEventPublic, 0)

	result, err := s.repo.ListPublicEvents(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-ListPublicEvents failed to list public events")
		return res, err
	}

	for _, data := range result.Data {
		var price string

		if data.Price == 0 {
			price = "Free event"
		} else {
			price = fmt.Sprintf("$%.2f", data.Price)
		}

		res.Data = append(res.Data, dto.ListEventPublic{
			Id:             data.Id,
			CommunityId:    data.CommunityId,
			TimezoneId:     data.TimezoneId,
			ProvinceId:     data.ProvinceId,
			CityId:         data.CityId,
			CommunityName:  data.CommunityName,
			Title:          data.Title,
			City:           data.City,
			Province:       data.Province,
			TzId:           data.TzId,
			GmtOffset:      data.GmtOffset,
			Latitude:       data.Latitude,
			Longitude:      data.Longitude,
			Datetime:       data.Datetime.Format(time.DateTime),
			Price:          data.Price,
			PriceFormatted: price,
			Slug:           data.Slug,
			ImgUrl:         data.ImgUrl,
			CreatedAt:      data.CreatedAt,
			UpdatedAt:      data.UpdatedAt,
		})

		crownerIds = append(crownerIds, data.Id)
	}

	res.Meta.Page = result.Page
	res.Meta.Paginate = result.Paginate
	res.Meta.TotalData = result.TotalData
	res.Meta.TotalPage = result.TotalPage

	if len(crownerIds) > 0 {
		tags, err := s.repo.ListPublicEventTags(ctx, crownerIds)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::crownerService-ListPublicEvents failed to list public event tags")
			return res, err
		}

		for i, data := range res.Data {
			tag, ok := tags[data.Id]
			if !ok {
				res.Data[i].Tags = make([]dto.EventPublicTag, 0)
				continue
			}

			res.Data[i].Tags = make([]dto.EventPublicTag, 0)
			for _, t := range tag {
				res.Data[i].Tags = append(res.Data[i].Tags, dto.EventPublicTag{
					Id:    t.Id,
					Title: t.Title,
				})
			}
		}
	}

	return res, nil
}

func (s *crownerService) DetailPublicEvent(ctx context.Context, req *dto.DetailPublicEventRequest) (dto.DetailPublicEventResponse, error) {
	return s.repo.DetailPublicEvent(ctx, req)
}

func (s *crownerService) Dashboard(ctx context.Context, req *dto.DashboardRequest) (dto.DashboardResponse, error) {
	return s.repo.Dashboard(ctx, req)
}

func (c *crownerService) ListInterests(ctx context.Context, req *dto.ListInterestRequest) (dto.ListInterestResponse, error) {
	return c.repo.ListInterests(ctx, req)
}

func (c *crownerService) ToggleInterest(ctx context.Context, req *dto.ToggleInterestRequest) (bool, error) {
	return c.repo.ToggleInterest(ctx, req)
}

func (c *crownerService) ToggleEventRsvp(ctx context.Context, req *dto.ToggleEventRsvpRequest) (bool, error) {
	return c.repo.ToggleEventRsvp(ctx, req)
}

func (c *crownerService) ListReservedEvents(ctx context.Context, req *dto.ListReservedEventRequest) (dto.ListReservedEventResponse, error) {
	return c.repo.ListReservedEvents(ctx, req)
}
