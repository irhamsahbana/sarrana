package countrysrv

import (
	"codebase-app/internal/core/dto"
	"codebase-app/internal/core/ports"
	"context"
)

type CountryService struct {
	repo ports.CountryRepository
}

func NewCountryService(countryRepository ports.CountryRepository) ports.CountryService {
	return &CountryService{countryRepository}
}

func (s *CountryService) FindAll(ctx context.Context) ([]*dto.CountryResponse, error) {
	countries, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	var response []*dto.CountryResponse
	for _, country := range countries {
		nameCode := country.Name + " (" + *country.Phonecode + ")"
		response = append(response, &dto.CountryResponse{
			Id:        country.Id,
			Name:      country.Name,
			Phonecode: country.Phonecode,
			NameCode:  &nameCode,
		})
	}

	return response, nil
}
