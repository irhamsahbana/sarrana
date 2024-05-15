package membermanagementsrv

import (
	"codebase-app/internal/core/dto"
	"codebase-app/internal/core/ports"
	"context"

	"github.com/rs/zerolog/log"
)

type MemberManagementService struct {
	repo      ports.MemberManagementRepository
	eventRepo ports.EventRepository
}

func NewMemberManagementService(repo ports.MemberManagementRepository, e ports.EventRepository) ports.MemberManagementService {
	return &MemberManagementService{
		repo:      repo,
		eventRepo: e,
	}
}

func (s *MemberManagementService) MemberList(ctx context.Context, req *dto.MemberListRequest) ([]*dto.MemberListResponse, *dto.Meta, error) {
	var (
		res = make([]*dto.MemberListResponse, 0)
	)

	users, meta, err := s.repo.FindMembers(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::MemberManagementService-MemberList could not find members")
		return nil, nil, err
	}

	for _, u := range users {
		res = append(res, &dto.MemberListResponse{
			Ulid:                u.Ulid,
			FirstName:           u.FirstName,
			LastName:            u.LastName,
			Email:               u.Email,
			SubscribeNewsletter: u.SubscribeNewsletter,
		})
	}

	return res, meta, nil
}

func (s *MemberManagementService) MemberDetail(ctx context.Context, req *dto.MemberDetailRequest) (*dto.MemberDetailResponse, error) {
	var (
		res *dto.MemberDetailResponse
	)

	u, err := s.repo.FindMemberDetail(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::MemberManagementService-MemberDetail could not find member")
		return nil, err
	}

	res = &dto.MemberDetailResponse{
		FirstName:           u.FirstName,
		LastName:            u.LastName,
		Email:               u.Email,
		SubscribeNewsletter: u.SubscribeNewsletter,
	}

	return res, nil
}

func (s *MemberManagementService) DeleteMember(ctx context.Context, req *dto.DeleteMemberRequest) error {
	err := s.repo.DeleteMember(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::MemberManagementService-DeleteMember could not delete member")
		return err
	}

	return nil
}

func (s *MemberManagementService) CreateMember(ctx context.Context, req *dto.CreateMemberRequest) (*dto.CreateMemberResponse, error) {
	var (
		res *dto.CreateMemberResponse
	)

	u, err := s.repo.CreateMember(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::MemberManagementService-CreateMember could not create member")
		return nil, err
	}

	// publish email verification
	err = s.eventRepo.PublishEmailRegisterNotification(ctx, u.Email)
	if err != nil {
		log.Error().Err(err).Msg("service::MemberManagementService-CreateMember could not publish email register notification")
		return nil, err
	}

	res = &dto.CreateMemberResponse{
		Ulid:                u.Ulid,
		FirstName:           u.FirstName,
		LastName:            u.LastName,
		Email:               u.Email,
		SubscribeNewsletter: u.SubscribeNewsletter,
	}

	return res, nil
}

func (s *MemberManagementService) UpdateMember(ctx context.Context, req *dto.UpdateMemberRequest) (*dto.UpdateMemberResponse, error) {
	var (
		res *dto.UpdateMemberResponse
	)

	_, err := s.repo.FindMemberDetail(ctx, &dto.MemberDetailRequest{Ulid: req.Ulid})
	if err != nil {
		log.Error().Err(err).Msg("service::MemberManagementService-UpdateMember could not find member")
		return nil, err
	}

	u, err := s.repo.UpdateMember(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::MemberManagementService-UpdateMember could not update member")
		return nil, err
	}

	res = &dto.UpdateMemberResponse{
		Ulid:                u.Ulid,
		FirstName:           u.FirstName,
		LastName:            u.LastName,
		Email:               u.Email,
		SubscribeNewsletter: u.SubscribeNewsletter,
	}

	return res, nil
}
