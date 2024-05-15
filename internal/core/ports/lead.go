package ports

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"
)

type LeadService interface {
	LeadList(ctx context.Context, req *dto.LeadListRequest) ([]*dto.LeadListResponse, *dto.Meta, error)
	LeadDetail(ctx context.Context, ulid string) (*dto.LeadDetailResponse, error)
}

type LeadRepository interface {
	LeadList(ctx context.Context, req *dto.LeadListRequest) ([]*domain.LeadWithUser, *dto.Meta, error)
	LeadDetail(ctx context.Context, ulid string) (*domain.Lead, *domain.User, error)
}
