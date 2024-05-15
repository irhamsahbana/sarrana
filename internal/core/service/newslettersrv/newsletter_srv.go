package newslettersrv

import (
	"codebase-app/internal/core/dto"
	"codebase-app/internal/core/ports"
	"context"

	"github.com/rs/zerolog/log"
)

type NewsletterService struct {
	repo ports.NewsletterRepository
}

func NewNewsletterService(r ports.NewsletterRepository) ports.NewsletterService {
	return &NewsletterService{
		repo: r,
	}
}

func (s *NewsletterService) CreateNewsletter(ctx context.Context, req *dto.CreateNewsletterRequest) (*dto.CreateNewsletterResponse, error) {
	var (
		res = &dto.CreateNewsletterResponse{}
	)

	if req.Img != nil {
		// save image to storage
		imgURL, err := s.repo.SaveImgToStorage(ctx, req)
		if err != nil {
			log.Error().Err(err).Msg("repository::NewsletterRepository-CreateNewsletter - Error while saving image to storage")
			return nil, err
		}

		req.Url = &imgURL
	}

	nl, err := s.repo.CreateNewsletter(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::NewsletterService-CreateNewsletter - Error while creating newsletter")
		return nil, err
	}

	res.Subject = nl.Subject
	res.ImgPath = nl.ImgPath

	return res, nil
}

func (s *NewsletterService) NewsletterList(ctx context.Context, req *dto.NewsletterListRequest) ([]*dto.NewsletterListResponse, *dto.Meta, error) {
	var (
		res = make([]*dto.NewsletterListResponse, 0)
	)

	nls, meta, err := s.repo.NewsletterList(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::NewsletterService-NewsletterList - Error while getting newsletter list")
		return nil, nil, err
	}

	for _, nl := range nls {
		res = append(res, &dto.NewsletterListResponse{
			Id:        nl.Id,
			Subject:   nl.Subject,
			CreatedAt: nl.CreatedAt,
		})
	}

	return res, meta, nil
}

func (s *NewsletterService) NewsletterDetail(ctx context.Context, req *dto.NewsletterDetailRequest) (*dto.NewsletterDetailResponse, error) {
	nl, u, err := s.repo.NewsletterDetail(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::NewsletterService-NewsletterDetail - Error while getting newsletter detail")
		return nil, err
	}

	res := &dto.NewsletterDetailResponse{
		UserId:    u.Id,
		FirstName: u.FirstName,
		LastName:  u.LastName,

		Subject: nl.Subject,
		Body:    nl.Body,
		ImgPath: nl.ImgPath,
	}

	return res, nil
}

func (s *NewsletterService) DeleteNewsletter(ctx context.Context, req *dto.DeleteNewsletterRequest) error {
	err := s.repo.DeleteNewsletter(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::NewsletterService-DeleteNewsletter - Error while deleting newsletter")
		return err
	}

	return nil
}

func (s *NewsletterService) UpdateNewsletter(ctx context.Context, req *dto.UpdateNewsletterRequest) (*dto.UpdateNewsletterResponse, error) {
	var (
		res = &dto.UpdateNewsletterResponse{}
	)

	nl, _, err := s.repo.NewsletterDetail(ctx, &dto.NewsletterDetailRequest{Id: req.Id})
	if err != nil {
		log.Error().Err(err).Msg("service::NewsletterService-UpdateNewsletter - Error while getting newsletter detail")
		return nil, err
	}
	req.ImgFilename = nl.ImgFilename

	_, err = s.repo.UpdateImgToStorage(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::NewsletterService-UpdateNewsletter - Error while updating image to storage")
		return nil, err
	}

	result, err := s.repo.UpdateNewsletter(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::NewsletterService-UpdateNewsletter - Error while updating newsletter")
		return nil, err
	}

	res.Subject = result.Subject
	res.Body = result.Body
	res.ImgPath = result.ImgPath

	return res, nil
}

func (s *NewsletterService) SendNewsletter(ctx context.Context, req *dto.SendNewsletterRequest) error {
	_, _, err := s.repo.NewsletterDetail(ctx, &dto.NewsletterDetailRequest{Id: req.NewsletterId})
	if err != nil {
		log.Error().Err(err).Msg("service::NewsletterService-SendNewsletter - Error while getting newsletter detail")
		return err
	}

	err = s.repo.SendNewsletter(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::NewsletterService-SendNewsletter - Error while sending newsletter")
		return err
	}

	return nil
}
