package service

import (
	"codebase-app/internal/module/tag/dto"
	"codebase-app/internal/module/tag/ports"
	"context"

	"github.com/rs/zerolog/log"
)

type tagService struct {
	repo ports.TagRepository
}

func NewTagService(r ports.TagRepository) ports.TagService {
	return &tagService{
		repo: r,
	}
}

func (s *tagService) TagList(ctx context.Context) ([]dto.TagListResponse, error) {
	var (
		parent = make([]dto.TagListResponse, 0)
	)

	tags, err := s.repo.TagList(ctx)
	if err != nil {
		log.Error().Err(err).Msg("service::tagService-TagList Error while getting tag list")
		return nil, err
	}

	for _, tag := range tags {
		if tag.ParentId == nil {
			child := make([]dto.TagListChild, 0)

			for _, t := range tags {
				if t.ParentId != nil && *t.ParentId == tag.Id {
					child = append(child, dto.TagListChild{
						Id:    t.Id,
						Title: t.Title,
					})
				}
			}

			parent = append(parent, dto.TagListResponse{
				Id:    tag.Id,
				Title: tag.Title,
				Child: child,
			})
		}
	}

	return parent, nil
}
