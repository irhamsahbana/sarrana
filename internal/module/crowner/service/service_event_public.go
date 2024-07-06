package service

import (
	"codebase-app/internal/module/crowner/dto"
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"
)

func (s *crownerService) ListPublicEvents(ctx context.Context, req *dto.ListPublicEventRequest) (dto.ListEventPublicResponse, error) {
	var (
		res        = dto.ListEventPublicResponse{}
		crownerIds = make([]string, 0)
	)
	res.Items = make([]dto.ListEventPublic, 0)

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

		res.Items = append(res.Items, dto.ListEventPublic{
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
		tags, err := s.repo.ListPublicCrownerTags(ctx, crownerIds)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::crownerService-ListPublicEvents failed to list public event tags")
			return res, err
		}

		for i, data := range res.Items {
			tag, ok := tags[data.Id]
			if !ok {
				res.Items[i].Tags = make([]dto.PublicTag, 0)
				continue
			}

			res.Items[i].Tags = make([]dto.PublicTag, 0)
			for _, t := range tag {
				res.Items[i].Tags = append(res.Items[i].Tags, dto.PublicTag{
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
