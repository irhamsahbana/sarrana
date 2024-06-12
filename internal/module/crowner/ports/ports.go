package ports

import (
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"context"
)

type CrownerRepository interface {
	CreatePubEvent(ctx context.Context, req *dto.CreatePubEventRequest) (domain.CreatePubEventResult, error)
	ListPubEvents(ctx context.Context, req *dto.ListPubEventRequest) (domain.PubEventsResult, error)
	DetailEvent(ctx context.Context, req *dto.DetailPubEventRequest) (domain.DetailEventResult, error)
	DeleteEvent(ctx context.Context, req *dto.DeletePubEventRequest) error
	UpdateEventVisibility(ctx context.Context, req *dto.UpdatePubEventVisibilityRequest) error
	UpdatePubEvent(ctx context.Context, req *dto.UpdatePubEventRequest) error
	ListEventInterests(ctx context.Context, req *dto.ListPubEventInterestRequest) (domain.EventInterestResult, error)
	ListEventRsvps(ctx context.Context, req *dto.ListPubEventRsvpsRequest) (domain.EventRsvpResult, error)

	UploadFile(ctx context.Context, req *dto.UploadFileRequest) (domain.UploadFileResult, error)
	DeleteFile(ctx context.Context, req *dto.DeleteFileRequest) error
}

type CrownerService interface {
	CreatePubEvent(ctx context.Context, req *dto.CreatePubEventRequest) error
	UpdatePubEvent(ctx context.Context, req *dto.UpdatePubEventRequest) error
	ListPubEvents(ctx context.Context, req *dto.ListPubEventRequest) (dto.ListPubEventResponse, error)
	DetailEvent(ctx context.Context, req *dto.DetailPubEventRequest) (dto.DetailPubEventResponse, error)
	DeleteEvent(ctx context.Context, req *dto.DeletePubEventRequest) error
	UpdateEventVisibility(ctx context.Context, req *dto.UpdatePubEventVisibilityRequest) error
	ListEventInterests(ctx context.Context, req *dto.ListPubEventInterestRequest) (dto.ListPubEventInterestsResponse, error)
	ListEventRsvps(ctx context.Context, req *dto.ListPubEventRsvpsRequest) (dto.ListPubEventRsvpsResponse, error)

	// admin-management
	// ListManagementEvents(ctx context.Context, req *dto.ListPubEventRequest) ([]dto.ListManagementEventResponse, error)
}
