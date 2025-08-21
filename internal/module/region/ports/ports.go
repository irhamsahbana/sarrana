package ports

import (
	"codebase-app/internal/module/region/domain"
	"codebase-app/internal/module/region/dto"
	"context"
)

type RegionRepository interface {
	ListStates(ctx context.Context, req *dto.ListStatesRequest) ([]domain.State, error)
	ListCities(ctx context.Context, req *dto.ListCitiesRequest) ([]domain.City, error)
	ListTimezones(ctx context.Context, req *dto.ListTimezonesRequest) ([]domain.Timezone, error)
}

type RegionService interface {
	ListStates(ctx context.Context, req *dto.ListStatesRequest) ([]dto.ListStatesResponse, error)
	ListCities(ctx context.Context, req *dto.ListCitiesRequest) ([]dto.ListCitiesResponse, error)
	ListTimezones(ctx context.Context, req *dto.ListTimezonesRequest) ([]dto.ListTimezonesResponse, error)
}
