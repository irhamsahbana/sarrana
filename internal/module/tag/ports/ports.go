package ports

import (
	"codebase-app/internal/module/tag/domain"
	"codebase-app/internal/module/tag/dto"
	"context"
)

type TagRepository interface {
	TagList(ctx context.Context) ([]domain.Tag, error)
}

type TagService interface {
	TagList(ctx context.Context) ([]dto.TagListResponse, error)
}
