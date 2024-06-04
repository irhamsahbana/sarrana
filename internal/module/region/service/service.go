package service

import (
	"codebase-app/internal/module/region/dto"
	"codebase-app/internal/module/region/ports"
	"context"

	"github.com/rs/zerolog/log"
)

type regionService struct {
	repo ports.RegionRepository
}

func NewRegionService(r ports.RegionRepository) ports.RegionService {
	return &regionService{repo: r}
}

func (s *regionService) ListStates(ctx context.Context, req *dto.ListStatesRequest) ([]dto.ListStatesResponse, error) {
	var (
		response = make([]dto.ListStatesResponse, 0)
	)

	result, err := s.repo.ListStates(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::regionService-ListStates Error while fetching states")
		return nil, err
	}

	for _, state := range result {
		response = append(response, dto.ListStatesResponse{
			Id:        state.Id,
			Name:      state.Name,
			Latitude:  state.Latitude,
			Longitude: state.Longitude,
		})
	}

	return response, nil
}

func (s *regionService) ListCities(ctx context.Context, req *dto.ListCitiesRequest) ([]dto.ListCitiesResponse, error) {
	var (
		response = make([]dto.ListCitiesResponse, 0)
	)

	result, err := s.repo.ListCities(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::regionService-ListCities Error while fetching cities")
		return nil, err
	}

	for _, city := range result {
		response = append(response, dto.ListCitiesResponse{
			Id:        city.Id,
			Name:      city.Name,
			Latitude:  city.Latitude,
			Longitude: city.Longitude,
		})
	}

	return response, nil
}

func (s *regionService) ListTimezones(ctx context.Context, req *dto.ListTimezonesRequest) ([]dto.ListTimezonesResponse, error) {
	var (
		response = make([]dto.ListTimezonesResponse, 0)
	)

	result, err := s.repo.ListTimezones(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::regionService-ListTimezones Error while fetching timezones")
		return nil, err
	}

	for _, timezone := range result {
		response = append(response, dto.ListTimezonesResponse{
			Id:        timezone.Id,
			TzId:      timezone.TzId,
			Label:     timezone.Label,
			GmtOffset: timezone.GmtOffset,
		})
	}

	return response, nil
}
