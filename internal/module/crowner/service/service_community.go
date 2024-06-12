package service

import (
	"codebase-app/internal/module/crowner/dto"
	"context"

	"github.com/rs/zerolog/log"
)

func (c *crownerService) CreateCommunity(ctx context.Context, req *dto.CreateCommunityRequest) error {
	if req.Image != nil {
		uploadResult, err := c.repo.UploadFile(ctx, &dto.UploadFileRequest{File: req.Image})
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::crownerService-CreateCommunity failed to upload file")
			return err
		}

		req.ImgUrl = &uploadResult.Url
		req.ImgFilename = &uploadResult.Filename
	}

	err := c.repo.CreateCommunity(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-CreateCommunity failed to create community")
		return err
	}

	return nil
}

func (c *crownerService) UpdateCommunity(ctx context.Context, req *dto.UpdateCommunityRequest) error {
	if req.Image != nil {
		detailReq := dto.DetailCommunityRequest{
			UserId: req.UserId,
			Id:     req.Id,
			Role:   req.Role,
		}
		detailRes, err := c.repo.DetailCommunity(ctx, &detailReq)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdateCommunity failed to get community detail")
			return err
		}

		if detailRes.ImgFilename != nil {
			err := c.repo.DeleteFile(ctx, &dto.DeleteFileRequest{FileName: *detailRes.ImgFilename})
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdateCommunity failed to delete file")
				return err
			}
		}

		uploadResult, err := c.repo.UploadFile(ctx, &dto.UploadFileRequest{File: req.Image})

		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdateCommunity failed to upload file")
			return err
		}

		req.ImgUrl = &uploadResult.Url
		req.ImgFilename = &uploadResult.Filename
	}

	err := c.repo.UpdateCommunity(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdateCommunity failed to update community")
		return err
	}

	return nil
}

func (c *crownerService) DeleteCommunity(ctx context.Context, req *dto.DeleteCommunityRequest) error {
	err := c.repo.DeleteCommunity(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-DeleteCommunity failed to delete community")
		return err
	}

	return nil
}

func (c *crownerService) DetailCommunity(ctx context.Context, req *dto.DetailCommunityRequest) (dto.DetailCommunityResponse, error) {
	panic("TODO: Implement")
	var (
		res = dto.DetailCommunityResponse{}
	)

	_, err := c.repo.DetailCommunity(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-DetailCommunity failed to get community detail")
		return dto.DetailCommunityResponse{}, err
	}

	return res, nil
}

func (c *crownerService) ListCommunities(ctx context.Context, req *dto.ListCommunityRequest) (dto.ListCommunityResponse, error) {
	panic("TODO: Implement")
	var (
		res = dto.ListCommunityResponse{}
	)

	_, err := c.repo.ListCommunities(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-ListCommunities failed to list communities")
		return dto.ListCommunityResponse{}, err
	}

	return res, nil
}

func (c *crownerService) ListCommunityFollowers(ctx context.Context, req *dto.ListCommunityFollowersRequest) (dto.ListCommunityFollowersResponse, error) {
	panic("TODO: Implement")
	var (
		res = dto.ListCommunityFollowersResponse{}
	)

	return res, nil
}
