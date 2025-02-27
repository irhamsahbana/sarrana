package service

import (
	integMixBread "codebase-app/internal/integration/mixbread"
	"codebase-app/internal/module/article/entity"
	"codebase-app/internal/module/article/ports"
	"codebase-app/pkg/errmsg"
	storagemanager "codebase-app/pkg/storage-manager"
	"context"

	"github.com/rs/zerolog/log"
)

var _ ports.ArticleService = &articleService{}

type articleService struct {
	repo     ports.ArticleRepository
	mixBread integMixBread.ServiceMixBread
}

func NewArticleService(repo ports.ArticleRepository, mb integMixBread.ServiceMixBread) *articleService {
	return &articleService{
		repo:     repo,
		mixBread: mb,
	}
}

func (s *articleService) CreateArticle(ctx context.Context, req *entity.CreateArticleRequest) (entity.UpsertArticleResponse, error) {
	var (
		res       entity.UpsertArticleResponse
		errCustom = errmsg.NewHttpErrors(400)
	)

	filename, url, err := storagemanager.UploadBase64ToDOSpace(ctx, "articles", &req.Image, 1000)
	if err != nil {
		req.RemoveImage()
		if err == storagemanager.ErrMaxFileSizeExceeded {
			log.Warn().Err(err).Any("payload", req).Msg("service::CreateArticle - image size exceeds the maximum allowed limit")
			errCustom = errmsg.NewHttpErrors(400).Add("image", "image size exceeds the maximum allowed limit: 1000KB")
			return res, errCustom
		}

		log.Error().Err(err).Any("payload", req).Msg("service::CreateArticle - failed to upload image to DOSpace")
		return res, err
	}
	embeddedData, errCreateEmbedd := s.mixBread.CreateEmbeddedData(ctx, req.Title+" "+req.Body)
	if errCreateEmbedd != nil {
		log.Warn().Err(errCustom).Any("payload", req).Msg("service::CreateArticle - no embedded data was found")
	}

	req.EmbeddedData = embeddedData
	req.ImageName = filename
	req.ImageUrl = url

	return s.repo.CreateArticle(ctx, req)
}

func (s *articleService) UpdateArticle(ctx context.Context, req *entity.UpdateArticleRequest) (entity.UpsertArticleResponse, error) {
	var (
		res       entity.UpsertArticleResponse
		errCustom = errmsg.NewHttpErrors(400)
	)

	if req.Image != "" {
		// Get the current article data
		current, err := s.repo.GetArticleResult(ctx, &entity.ArticleByIdRequest{Id: req.Id})
		if err != nil {
			return res, err
		}

		// Upload the new image
		filename, url, err := storagemanager.UploadBase64ToDOSpace(ctx, "articles", &req.Image, 1000)
		if err != nil {
			req.RemoveImage()
			if err == storagemanager.ErrMaxFileSizeExceeded {
				log.Warn().Err(err).Any("payload", req).Msg("service::UpdateArticle - image size exceeds the maximum allowed limit")
				errCustom := errmsg.NewHttpErrors(400).Add("image", "image size exceeds the maximum allowed limit: 1000KB")
				return res, errCustom
			}

			log.Error().Err(err).Any("payload", req).Msg("service::UpdateArticle - failed to upload image to DOSpace")
			return res, err
		}

		// delete the current image
		if current.ImageFilename != "" {
			err := storagemanager.DeleteFileFromDOSpace(ctx, current.ImageFilename)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("service::UpdateArticle - failed to delete current image from DOSpace")
				return res, err
			}
		}

		req.ImageName = filename
		req.ImageUrl = url
	}
	embeddedData, errCreateEmbedd := s.mixBread.CreateEmbeddedData(ctx, req.Title+" "+req.Body)
	if errCreateEmbedd != nil {
		log.Warn().Err(errCustom).Any("payload", req).Msg("service::CreateArticle - no embedded data was found")
	}
	req.EmbeddedData = embeddedData

	return s.repo.UpdateArticle(ctx, req)
}

func (s *articleService) GetArticleCategories(ctx context.Context) ([]entity.ArticleCategories, error) {
	return s.repo.GetArticleCategories(ctx)
}

func (s *articleService) DeleteArticle(ctx context.Context, req *entity.DeleteArticleRequest) error {
	return s.repo.DeleteArticle(ctx, req)
}

func (s *articleService) GetArticles(ctx context.Context, req *entity.GetArticlesRequest) (entity.GetArticlesResponse, error) {
	return s.repo.GetArticles(ctx, req)
}

func (s *articleService) GetArticle(ctx context.Context, req *entity.ArticleByIdRequest) (entity.GetArticleResponse, error) {
	return s.repo.GetArticle(ctx, req)
}
