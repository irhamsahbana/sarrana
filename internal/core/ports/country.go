package ports

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"
)

type CountryService interface {
	FindAll(ctx context.Context) ([]*dto.CountryResponse, error)
}

type CountryRepository interface {
	FindAll(ctx context.Context) ([]*domain.Country, error)
}
