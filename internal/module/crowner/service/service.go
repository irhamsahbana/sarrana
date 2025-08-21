package service

import (
	integdospace "codebase-app/internal/integration/digitaloceanspace"
	integfcm "codebase-app/internal/integration/fcm"
	entfcm "codebase-app/internal/integration/fcm/entity"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/internal/module/crowner/entity"
	"codebase-app/internal/module/crowner/ports"
	"context"

	"github.com/rs/zerolog/log"
)

type crownerService struct {
	repo     ports.CrownerRepository
	storage  integdospace.DigitaloceanSpaceContract
	notifier integfcm.FCMContract
}

func NewCrownerService(
	r ports.CrownerRepository,
	s integdospace.DigitaloceanSpaceContract,
	n integfcm.FCMContract,
) ports.CrownerService {
	return &crownerService{
		repo:     r,
		storage:  s,
		notifier: n,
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
	result, err := c.repo.ToggleInterest(ctx, req)
	if err != nil {
		return result.IsInterested, err
	}

	if result.IsInterested {
		payload := entfcm.NotificationRequest{
			NotificationId: result.NotificationId,
		}
		go func() {
			_ = c.notifier.SendNotificationById(ctx, &payload)
		}()
	}

	return result.IsInterested, nil
}

func (c *crownerService) ToggleEventRsvp(ctx context.Context, req *dto.ToggleEventRsvpRequest) (bool, error) {
	result, err := c.repo.ToggleEventRsvp(ctx, req)
	if err != nil {
		return result.IsRsvp, err
	}

	if result.IsRsvp {
		payload := entfcm.NotificationRequest{
			NotificationId: result.NotificationId,
		}
		go func() {
			_ = c.notifier.SendNotificationById(ctx, &payload)
		}()
	}

	return result.IsRsvp, nil
}

func (c *crownerService) ListReservedEvents(ctx context.Context, req *dto.ListReservedEventRequest) (dto.ListReservedEventResponse, error) {
	return c.repo.ListReservedEvents(ctx, req)
}

func (c *crownerService) ListPublicCommunities(ctx context.Context, req *dto.ListPublicCommunityRequest) (dto.ListPublicCommunityResponse, error) {
	var crownerIds = make([]string, 0)

	resp, err := c.repo.ListPublicCommunities(ctx, req)
	if err != nil {
		return resp, err
	}

	for _, data := range resp.Items {
		crownerIds = append(crownerIds, data.Id)
	}

	if len(crownerIds) > 0 {
		tags, err := c.repo.ListPublicCrownerTags(ctx, crownerIds)
		if err != nil {
			return resp, err
		}

		for i, data := range resp.Items {
			tag, ok := tags[data.Id]
			if !ok {
				resp.Items[i].Tags = make([]dto.PublicTag, 0)
				continue
			}

			resp.Items[i].Tags = make([]dto.PublicTag, 0)
			for _, t := range tag {
				resp.Items[i].Tags = append(resp.Items[i].Tags, dto.PublicTag{
					Id:    t.Id,
					Title: t.Title,
				})
			}
		}
	}

	return resp, nil
}

func (c *crownerService) DetailPublicCommunity(ctx context.Context, req *dto.DetailPublicCommunityRequest) (dto.DetailPublicCommunityResponse, error) {
	return c.repo.DetailPublicCommunity(ctx, req)
}

func (c *crownerService) ListPublicCommunityTutors(ctx context.Context, req *dto.ListPublicCommunityTutorRequest) (dto.ListPublicCommunityTutorResponse, error) {
	var crownerIds = make([]string, 0)

	resp, err := c.repo.ListPublicCommunityTutors(ctx, req)
	if err != nil {
		return resp, err
	}

	for _, data := range resp.Items {
		crownerIds = append(crownerIds, data.Id)
	}

	if len(crownerIds) > 0 {
		tags, err := c.repo.ListPublicCrownerTags(ctx, crownerIds)
		if err != nil {
			return resp, err
		}

		for i, data := range resp.Items {
			tag, ok := tags[data.Id]
			if !ok {
				resp.Items[i].Tags = make([]dto.PublicTag, 0)
				continue
			}

			resp.Items[i].Tags = make([]dto.PublicTag, 0)
			for _, t := range tag {
				resp.Items[i].Tags = append(resp.Items[i].Tags, dto.PublicTag{
					Id:    t.Id,
					Title: t.Title,
				})
			}
		}
	}

	return resp, nil
}

func (c *crownerService) DetailPublicCommunityTutor(ctx context.Context, req *dto.DetailPublicCommunityTutorRequest) (dto.DetailPublicCommunityTutorResponse, error) {
	return c.repo.DetailPublicCommunityTutor(ctx, req)
}

func (c *crownerService) GlobalSearch(ctx context.Context, req *dto.GlobalSearchRequest) (dto.GlobalSearchResponse, error) {
	return c.repo.GlobalSearch(ctx, req)
}

func (c *crownerService) RelatedCrowners(ctx context.Context, req *dto.RelatedCrownersRequest) (dto.RelatedCrownersResponse, error) {
	resp, err := c.repo.RelatedCrowners(ctx, req)
	if err != nil {
		return resp, err
	}

	if len(resp.Items) > 0 {
		var crownerIds = make([]string, 0)

		for _, data := range resp.Items {
			crownerIds = append(crownerIds, data.Id)
		}

		tags, err := c.repo.ListPublicCrownerTags(ctx, crownerIds)
		if err != nil {
			return resp, err
		}

		for i, data := range resp.Items {
			tag, ok := tags[data.Id]
			if !ok {
				resp.Items[i].Tags = make([]dto.PublicTag, 0)
				continue
			}

			resp.Items[i].Tags = make([]dto.PublicTag, 0)
			for _, t := range tag {
				resp.Items[i].Tags = append(resp.Items[i].Tags, dto.PublicTag{
					Id:    t.Id,
					Title: t.Title,
				})
			}
		}
	}

	return resp, nil
}

func (c *crownerService) GetLanding(ctx context.Context) (entity.GetLandingResponse, error) {
	return c.repo.GetLanding(ctx)
}
