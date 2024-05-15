package leadsrv

import (
	"codebase-app/internal/core/dto"
	"codebase-app/internal/core/ports"
	"context"

	"github.com/rs/zerolog/log"
)

type LeadService struct {
	repo ports.LeadRepository
}

func NewProductService(leadRepository ports.LeadRepository) ports.LeadService {
	return &LeadService{
		repo: leadRepository,
	}
}

func (s *LeadService) LeadList(ctx context.Context, req *dto.LeadListRequest) ([]*dto.LeadListResponse, *dto.Meta, error) {
	var (
		leadListResponse = make([]*dto.LeadListResponse, 0)
	)

	leads, meta, err := s.repo.LeadList(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::LeadService-LeadList unable to get leads")
		return nil, nil, err
	}

	for _, lead := range leads {
		leadListResponse = append(leadListResponse, &dto.LeadListResponse{
			Ulid:          lead.Ulid,
			SearchKeyword: lead.SearchKeyword,
			SearchResult:  lead.SearchResult,
			UserId:        lead.UserId,
			FirstName:     lead.FirstName,
			LastName:      lead.LastName,
			Email:         lead.Email,
		})
	}

	return leadListResponse, meta, nil
}

func (s *LeadService) LeadDetail(ctx context.Context, ulid string) (*dto.LeadDetailResponse, error) {
	var res dto.LeadDetailResponse

	lead, user, err := s.repo.LeadDetail(ctx, ulid)
	if err != nil {
		log.Error().Err(err).Msg("service::LeadService-LeadDetail unable to get lead")
		return nil, err
	}

	res = dto.LeadDetailResponse{
		Ulid:          lead.Ulid,
		SearchKeyword: lead.SearchKeyword,
		SearchResult:  lead.SearchResult,
		UserId:        lead.UserId,
		FirstName:     user.FirstName,
		LastName:      user.LastName,
		Email:         user.Email,
	}

	return &res, nil
}
