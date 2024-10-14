package ports

import (
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/internal/module/crowner/entity"
	"context"
)

type CrownerRepository interface {
	// public
	GlobalSearch(ctx context.Context, req *dto.GlobalSearchRequest) (dto.GlobalSearchResponse, error)
	ListPublicEvents(ctx context.Context, req *dto.ListPublicEventRequest) (domain.EventsResult, error)
	ListPublicCrownerTags(ctx context.Context, crownerIds []string) (map[string][]domain.CrownerResultTag, error)
	DetailPublicEvent(ctx context.Context, req *dto.DetailPublicEventRequest) (dto.DetailPublicEventResponse, error)
	ListPublicCommunities(ctx context.Context, req *dto.ListPublicCommunityRequest) (dto.ListPublicCommunityResponse, error)
	DetailPublicCommunity(ctx context.Context, req *dto.DetailPublicCommunityRequest) (dto.DetailPublicCommunityResponse, error)
	ListPublicCommunityTutors(ctx context.Context, req *dto.ListPublicCommunityTutorRequest) (dto.ListPublicCommunityTutorResponse, error)
	DetailPublicCommunityTutor(ctx context.Context, req *dto.DetailPublicCommunityTutorRequest) (dto.DetailPublicCommunityTutorResponse, error)
	RelatedCrowners(ctx context.Context, req *dto.RelatedCrownersRequest) (dto.RelatedCrownersResponse, error)

	Dashboard(ctx context.Context, req *dto.DashboardRequest) (dto.DashboardResponse, error)

	CreateEvent(ctx context.Context, req *dto.CreateEventRequest) (domain.CreateEventResult, error)
	ListEvents(ctx context.Context, req *dto.ListEventRequest) (domain.EventsResult, error)
	DetailEvent(ctx context.Context, req *dto.DetailEventRequest) (domain.DetailEventResult, error)
	DeleteEvent(ctx context.Context, req *dto.DeleteEventRequest) error
	UpdateEvent(ctx context.Context, req *dto.UpdateEventRequest) error
	ListEventInterests(ctx context.Context, req *dto.ListEventInterestRequest) (domain.InterestResult, error)
	ListEventRsvps(ctx context.Context, req *dto.ListEventRsvpsRequest) (domain.EventRsvpResult, error)

	UpdateVisibility(ctx context.Context, req *dto.UpdateVisibilityRequest) error
	UpdateAcceptanceStatus(ctx context.Context, req *dto.UpdateAcceptanceStatusRequest) error

	CreateCommunity(ctx context.Context, req *dto.CreateCommunityRequest) error
	UpdateCommunity(ctx context.Context, req *dto.UpdateCommunityRequest) error
	DeleteCommunity(ctx context.Context, req *dto.DeleteCommunityRequest) error
	DetailCommunity(ctx context.Context, req *dto.DetailCommunityRequest) (domain.DetailCommunityResult, error)
	ListCommunities(ctx context.Context, req *dto.ListCommunityRequest) (domain.CommunitiesResult, error)
	ListCommunityFollowers(ctx context.Context, req *dto.ListCommunityFollowersRequest) (domain.CommunityFollowersResult, error)

	CreateCommunityTutor(ctx context.Context, req *dto.CreateCommunityTutorRequest) error
	UpdateCommunityTutor(ctx context.Context, req *dto.UpdateCommunityTutorRequest) error
	DeleteCommunityTutor(ctx context.Context, req *dto.DeleteCommunityTutorRequest) error
	DetailCommunityTutor(ctx context.Context, req *dto.DetailCommunityTutorRequest) (domain.DetailCommunityTutorResult, error)
	ListCommunityTutors(ctx context.Context, req *dto.ListCommunityTutorRequest) (domain.CommunityTutorsResult, error)
	ListCommunityTutorInterests(ctx context.Context, req *dto.ListCommunityTutorInterestsRequest) (domain.InterestResult, error)

	// subscriber
	ListInterests(ctx context.Context, req *dto.ListInterestRequest) (dto.ListInterestResponse, error)
	ListReservedEvents(ctx context.Context, req *dto.ListReservedEventRequest) (dto.ListReservedEventResponse, error)
	ToggleInterest(ctx context.Context, req *dto.ToggleInterestRequest) (result dto.ToggleInterestResult, err error)
	ToggleEventRsvp(ctx context.Context, req *dto.ToggleEventRsvpRequest) (result dto.ToggleEventRsvpResult, err error)

	GetLanding(ctx context.Context) (entity.GetLandingResponse, error)
}

type CrownerService interface {
	// public
	GlobalSearch(ctx context.Context, req *dto.GlobalSearchRequest) (dto.GlobalSearchResponse, error)
	ListPublicEvents(ctx context.Context, req *dto.ListPublicEventRequest) (dto.ListEventPublicResponse, error)
	DetailPublicEvent(ctx context.Context, req *dto.DetailPublicEventRequest) (dto.DetailPublicEventResponse, error)
	ListPublicCommunities(ctx context.Context, req *dto.ListPublicCommunityRequest) (dto.ListPublicCommunityResponse, error)
	DetailPublicCommunity(ctx context.Context, req *dto.DetailPublicCommunityRequest) (dto.DetailPublicCommunityResponse, error)
	ListPublicCommunityTutors(ctx context.Context, req *dto.ListPublicCommunityTutorRequest) (dto.ListPublicCommunityTutorResponse, error)
	DetailPublicCommunityTutor(ctx context.Context, req *dto.DetailPublicCommunityTutorRequest) (dto.DetailPublicCommunityTutorResponse, error)
	RelatedCrowners(ctx context.Context, req *dto.RelatedCrownersRequest) (dto.RelatedCrownersResponse, error)

	Dashboard(ctx context.Context, req *dto.DashboardRequest) (dto.DashboardResponse, error)

	CreateEvent(ctx context.Context, req *dto.CreateEventRequest) error
	UpdateEvent(ctx context.Context, req *dto.UpdateEventRequest) error
	ListEvents(ctx context.Context, req *dto.ListEventRequest) (dto.ListEventResponse, error)
	DetailEvent(ctx context.Context, req *dto.DetailEventRequest) (dto.DetailEventResponse, error)
	DeleteEvent(ctx context.Context, req *dto.DeleteEventRequest) error
	ListEventInterests(ctx context.Context, req *dto.ListEventInterestRequest) (dto.ListEventInterestsResponse, error)
	ListEventRsvps(ctx context.Context, req *dto.ListEventRsvpsRequest) (dto.ListEventRsvpsResponse, error)

	UpdateVisibility(ctx context.Context, req *dto.UpdateVisibilityRequest) error
	UpdateAcceptanceStatus(ctx context.Context, req *dto.UpdateAcceptanceStatusRequest) error

	CreateCommunity(ctx context.Context, req *dto.CreateCommunityRequest) error
	UpdateCommunity(ctx context.Context, req *dto.UpdateCommunityRequest) error
	DeleteCommunity(ctx context.Context, req *dto.DeleteCommunityRequest) error
	DetailCommunity(ctx context.Context, req *dto.DetailCommunityRequest) (dto.DetailCommunityResponse, error)
	ListCommunities(ctx context.Context, req *dto.ListCommunityRequest) (dto.ListCommunityResponse, error)
	ListCommunityFollowers(ctx context.Context, req *dto.ListCommunityFollowersRequest) (dto.ListCommunityFollowersResponse, error)

	CreateCommunityTutor(ctx context.Context, req *dto.CreateCommunityTutorRequest) error
	UpdateCommunityTutor(ctx context.Context, req *dto.UpdateCommunityTutorRequest) error
	DeleteCommunityTutor(ctx context.Context, req *dto.DeleteCommunityTutorRequest) error
	DetailCommunityTutor(ctx context.Context, req *dto.DetailCommunityTutorRequest) (dto.DetailCommunityTutorResponse, error)
	ListCommunityTutors(ctx context.Context, req *dto.ListCommunityTutorRequest) (dto.ListCommunityTutorResponse, error)
	ListCommunityTutorInterests(ctx context.Context, req *dto.ListCommunityTutorInterestsRequest) (dto.ListCommunityTutorInterestsResponse, error)

	// subscriber
	ListInterests(ctx context.Context, req *dto.ListInterestRequest) (dto.ListInterestResponse, error)
	ListReservedEvents(ctx context.Context, req *dto.ListReservedEventRequest) (dto.ListReservedEventResponse, error)
	ToggleInterest(ctx context.Context, req *dto.ToggleInterestRequest) (isInterested bool, err error)
	ToggleEventRsvp(ctx context.Context, req *dto.ToggleEventRsvpRequest) (isRsvp bool, err error)

	GetLanding(ctx context.Context) (entity.GetLandingResponse, error)
}
