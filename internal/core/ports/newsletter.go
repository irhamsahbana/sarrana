package ports

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"
)

type NewsletterService interface {
	CreateNewsletter(ctx context.Context, req *dto.CreateNewsletterRequest) (*dto.CreateNewsletterResponse, error)
	NewsletterList(ctx context.Context, req *dto.NewsletterListRequest) ([]*dto.NewsletterListResponse, *dto.Meta, error)
	NewsletterDetail(ctx context.Context, req *dto.NewsletterDetailRequest) (*dto.NewsletterDetailResponse, error)
	DeleteNewsletter(ctx context.Context, req *dto.DeleteNewsletterRequest) error
	UpdateNewsletter(ctx context.Context, req *dto.UpdateNewsletterRequest) (*dto.UpdateNewsletterResponse, error)

	SendNewsletter(ctx context.Context, req *dto.SendNewsletterRequest) error
}

type NewsletterRepository interface {
	CreateNewsletter(ctx context.Context, req *dto.CreateNewsletterRequest) (*domain.Newsletter, error)
	NewsletterList(ctx context.Context, req *dto.NewsletterListRequest) ([]*domain.Newsletter, *dto.Meta, error)
	NewsletterDetail(ctx context.Context, req *dto.NewsletterDetailRequest) (*domain.Newsletter, *domain.User, error)
	DeleteNewsletter(ctx context.Context, req *dto.DeleteNewsletterRequest) error
	UpdateNewsletter(ctx context.Context, req *dto.UpdateNewsletterRequest) (*domain.Newsletter, error)

	SendNewsletter(ctx context.Context, req *dto.SendNewsletterRequest) error
	SaveImgToStorage(ctx context.Context, req *dto.CreateNewsletterRequest) (url string, err error)
	UpdateImgToStorage(ctx context.Context, req *dto.UpdateNewsletterRequest) (url string, err error)
}
