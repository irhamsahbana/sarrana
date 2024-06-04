package service

import (
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/internal/module/crowner/ports"
	"context"

	"github.com/rs/zerolog/log"
)

type crownerService struct {
	repo ports.CrownerRepository
}

func NewCrownerService(repo ports.CrownerRepository) ports.CrownerService {
	return &crownerService{
		repo: repo,
	}
}

func (s *crownerService) CreatePubEvent(ctx context.Context, req *dto.CreatePubEventRequest) error {
	if req.Image != nil {
		uploadResult, err := s.repo.UploadFile(ctx, &dto.UploadFileRequest{File: req.Image})
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::crownerService-CreatePubEvent failed to upload file")
			return err
		}

		log.Debug().Any("uploadResult", uploadResult).Msg("service::crownerService-CreatePubEvent file uploaded successfully")

		req.ImgUrl = &uploadResult.Url
		req.ImgFilename = &uploadResult.Filename
	}

	_, err := s.repo.CreatePubEvent(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-CreatePubEvent failed to create pub event")
		return err
	}

	return nil
}

func (c *crownerService) ListPubEvents(ctx context.Context, req *dto.ListPubEventRequest) ([]dto.ListPubEventResponse, error) {
	panic("TODO: Implement")
}
