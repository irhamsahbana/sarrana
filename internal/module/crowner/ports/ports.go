package ports

import (
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"context"
)

type CrownerRepository interface {
	CreatePubEvent(ctx context.Context, req *dto.CreatePubEventRequest) (domain.CreatePubEventResult, error)
	ListPubEvents(ctx context.Context, req *dto.ListPubEventRequest) ([]domain.ListPubEventResult, error)

	UploadFile(ctx context.Context, req *dto.UploadFileRequest) (domain.UploadFileResult, error)
	DeleteFile(ctx context.Context, req *dto.DeleteFileRequest) error
}

type CrownerService interface {
	CreatePubEvent(ctx context.Context, req *dto.CreatePubEventRequest) error
	ListPubEvents(ctx context.Context, req *dto.ListPubEventRequest) ([]dto.ListPubEventResponse, error)
}
