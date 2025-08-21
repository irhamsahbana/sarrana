package service

import (
	"codebase-app/internal/integration/digitaloceanspace/entity"
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/rs/zerolog/log"
)

func (c *crownerService) CreateCommunity(ctx context.Context, req *dto.CreateCommunityRequest) error {
	if req.Image != nil {
		uploadResult, err := c.storage.UploadFile(ctx, &entity.UploadFileRequest{File: req.Image})
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::crownerService-CreateCommunity failed to upload file")
			return err
		}

		req.ImgUrl = &uploadResult.Url
		req.ImgFilename = &uploadResult.FileName
	}

	err := c.repo.CreateCommunity(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-CreateCommunity failed to create community")
		return err
	}

	return nil
}

func (c *crownerService) UpdateCommunity(ctx context.Context, req *dto.UpdateCommunityRequest) error {
	detailRes, err := c.CommunityAuthorized(ctx, &dto.DetailCommunityRequest{Id: req.Id, UserId: req.UserId, Role: req.Role})
	if err != nil {
		return err
	}

	if req.Image != nil {
		if detailRes.ImgFilename != nil {
			err := c.storage.DeleteFile(ctx, &entity.DeleteFileRequest{FileName: *detailRes.ImgFilename})
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdateCommunity failed to delete file")
				return err
			}
		}

		uploadResult, err := c.storage.UploadFile(ctx, &entity.UploadFileRequest{File: req.Image})

		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdateCommunity failed to upload file")
			return err
		}

		req.ImgUrl = &uploadResult.Url
		req.ImgFilename = &uploadResult.FileName
	}

	err = c.repo.UpdateCommunity(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-UpdateCommunity failed to update community")
		return err
	}

	return nil
}

func (c *crownerService) DeleteCommunity(ctx context.Context, req *dto.DeleteCommunityRequest) error {
	_, err := c.CommunityAuthorized(ctx, &dto.DetailCommunityRequest{Id: req.Id, UserId: req.UserId, Role: req.Role})
	if err != nil {
		return err
	}

	err = c.repo.DeleteCommunity(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-DeleteCommunity failed to delete community")
		return err
	}

	return nil
}

func (c *crownerService) DetailCommunity(ctx context.Context, req *dto.DetailCommunityRequest) (dto.DetailCommunityResponse, error) {
	var (
		res = dto.DetailCommunityResponse{}
	)

	res.Tags = make([]dto.CrownerTag, 0)

	result, err := c.repo.DetailCommunity(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-DetailCommunity failed to get community detail")
		return dto.DetailCommunityResponse{}, err
	}

	res.Id = result.Id
	res.CityId = result.CityId
	res.ProvinceId = result.ProvinceId
	res.Title = result.Title
	res.City = result.City
	res.Province = result.Province
	res.Address = result.Address
	res.Lat = result.Lat
	res.Long = result.Long
	res.AcceptanceStat = domain.AcceptanceStatusString(int(result.AcceptanceStat))
	res.IsVisible = result.IsVisible
	res.About = result.About
	res.ImgUrl = result.ImgUrl
	res.FollowerCounter = result.FollowerCounter
	res.CreatedAt = result.CreatedAt
	res.UpdatedAt = result.UpdatedAt

	for _, item := range result.Tags {
		res.Tags = append(res.Tags, dto.CrownerTag{
			Id:    item.Id,
			Title: item.Title,
		})
	}

	return res, nil
}

func (c *crownerService) ListCommunities(ctx context.Context, req *dto.ListCommunityRequest) (dto.ListCommunityResponse, error) {
	var (
		res = dto.ListCommunityResponse{}
	)

	res.Data = make([]dto.ListCommunity, 0)

	result, err := c.repo.ListCommunities(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-ListCommunities failed to list communities")
		return res, err
	}

	for _, item := range result.Data {
		res.Data = append(res.Data, dto.ListCommunity{
			Id:             item.Id,
			CityId:         item.CityId,
			ProvinceId:     item.ProvinceId,
			Title:          item.Title,
			City:           item.City,
			Province:       item.Province,
			AcceptanceStat: domain.AcceptanceStatusString(int(item.AcceptanceStat)),
			IsVisible:      item.IsVisible,
			ImgUrl:         item.ImgUrl,
			CreatedAt:      item.CreatedAt,
			UpdatedAt:      item.UpdatedAt,
		})
	}

	res.Meta.TotalData = result.TotalData
	res.Meta.Paginate = result.Paginate
	res.Meta.Page = result.Page
	res.Meta.TotalPage = result.TotalPage

	return res, nil
}

func (c *crownerService) ListCommunityFollowers(ctx context.Context, req *dto.ListCommunityFollowersRequest) (dto.ListCommunityFollowersResponse, error) {
	var (
		res = dto.ListCommunityFollowersResponse{}
	)
	res.Data = make([]dto.ListCommunityFollower, 0)

	result, err := c.repo.ListCommunityFollowers(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-ListCommunityFollowers failed to list community followers")
		return res, err
	}

	for _, item := range result.Data {
		res.Data = append(res.Data, dto.ListCommunityFollower{
			UserId: item.UserId,
			Fname:  item.Fname,
			Lname:  item.Lname,
			Email:  item.Email,
			ImgUrl: item.ImgUrl,
		})
	}

	res.Meta.TotalData = result.TotalData
	res.Meta.Paginate = result.Paginate
	res.Meta.Page = result.Page
	res.Meta.TotalPage = result.TotalPage

	return res, nil
}

// helper function to check if user is authorized to update/delete community
func (c *crownerService) CommunityAuthorized(ctx context.Context, req *dto.DetailCommunityRequest) (domain.DetailCommunityResult, error) {
	result, err := c.repo.DetailCommunity(ctx, req)
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("service::crownerService-CommunityAuthorized failed to get community detail")
		return result, err
	}

	// check if user is not superadmin or admin, then check if user is not the owner of the community
	if result.UserId != req.UserId && req.Role != "superadmin" && req.Role != "admin" {
		log.Warn().Any("payload", req).Msg("service::crownerService-CommunityAuthorized failed to validate user")
		return result, errmsg.NewHttpErrors(403, errmsg.WithMessage("User not authorized to modify community"))
	}

	return result, nil
}
