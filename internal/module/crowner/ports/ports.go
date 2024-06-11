package ports

import (
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"context"
)

type CrownerRepository interface {
	CreatePubEvent(ctx context.Context, req *dto.CreatePubEventRequest) (domain.CreatePubEventResult, error)
	ListPubEvents(ctx context.Context, req *dto.ListPubEventRequest) ([]domain.ListPubEventResult, error)
	DetailEvent(ctx context.Context, req *dto.DetailPubEventRequest) (domain.DetailEventResult, error)

	UploadFile(ctx context.Context, req *dto.UploadFileRequest) (domain.UploadFileResult, error)
	DeleteFile(ctx context.Context, req *dto.DeleteFileRequest) error
}

type CrownerService interface {
	CreatePubEvent(ctx context.Context, req *dto.CreatePubEventRequest) error
	ListPubEvents(ctx context.Context, req *dto.ListPubEventRequest) ([]dto.ListPubEventResponse, error)
	DetailEvent(ctx context.Context, req *dto.DetailPubEventRequest) (dto.DetailPubEventResponse, error)

	//admin-management
	// ListManagementEvents(ctx context.Context, req *dto.ListPubEventRequest) ([]dto.ListManagementEventResponse, error)
}
