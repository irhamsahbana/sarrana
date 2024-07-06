package service

import (
	integration "codebase-app/internal/integration/digitaloceanspace"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/internal/module/crowner/ports"
	"context"

	"github.com/rs/zerolog/log"
)

type crownerService struct {
	repo    ports.CrownerRepository
	storage integration.DigitaloceanSpaceContract
}

func NewCrownerService(r ports.CrownerRepository, s integration.DigitaloceanSpaceContract) ports.CrownerService {
	return &crownerService{
		repo:    r,
		storage: s,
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

func (c *crownerService) ListPublicCommunities(ctx context.Context, req *dto.ListPublicCommunityRequest) (dto.ListPublicCommunityResponse, error) {
	return c.repo.ListPublicCommunities(ctx, req)
}

func (c *crownerService) DetailPublicCommunity(ctx context.Context, req *dto.DetailPublicCommunityRequest) (dto.DetailPublicCommunityResponse, error) {
	return c.repo.DetailPublicCommunity(ctx, req)
}

func (c *crownerService) ListPublicCommunityTutors(ctx context.Context, req *dto.ListPublicCommunityTutorRequest) (dto.ListPublicCommunityTutorResponse, error) {
	return c.repo.ListPublicCommunityTutors(ctx, req)
}

func (c *crownerService) DetailPublicCommunityTutor(ctx context.Context, req *dto.DetailPublicCommunityTutorRequest) (dto.DetailPublicCommunityTutorResponse, error) {
	return c.repo.DetailPublicCommunityTutor(ctx, req)
}
