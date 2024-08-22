package service

import (
	"codebase-app/internal/module/article/entity"
	"codebase-app/internal/module/article/ports"
	"codebase-app/pkg/errmsg"
	storagemanager "codebase-app/pkg/storage-manager"
	"context"

	"github.com/rs/zerolog/log"
)

var _ ports.ArticleService = &articleService{}

type articleService struct {
	repo ports.ArticleRepository
}

func NewArticleService(repo ports.ArticleRepository) *articleService {
	return &articleService{
		repo: repo,
	}
}

func (s *articleService) CreateArticle(ctx context.Context, req *entity.CreateArticleRequest) (entity.UpsertArticleResponse, error) {
	var res entity.UpsertArticleResponse

	filename, url, err := storagemanager.UploadBase64ToDOSpace(ctx, "articles", req.Image, 100)
	if err != nil {
		req.RemoveImage()
		if err == storagemanager.ErrMaxFileSizeExceeded {
			log.Warn().Err(err).Any("payload", req).Msg("service::CreateArticle - image size exceeds the maximum allowed limit")
			errCustom := errmsg.NewHttpErrors(400).Add("image", "image size exceeds the maximum allowed limit: 100KB.")
			return res, errCustom
		}

		log.Error().Err(err).Any("payload", req).Msg("service::CreateArticle - failed to upload image to DOSpace")
		return res, err
	}

	req.ImageName = filename
	req.ImageUrl = url

	return s.repo.CreateArticle(ctx, req)
}

func (s *articleService) DeleteArticle(ctx context.Context, req *entity.ArticleByIdRequest) error {
	panic("TODO: Implement")
}

func (s *articleService) GetArticles(ctx context.Context, req *entity.GetArticlesRequest) (entity.GetArticlesResponse, error) {
	return s.repo.GetArticles(ctx, req)
}

func (s *articleService) GetArticle(ctx context.Context, req *entity.ArticleByIdRequest) (entity.GetArticleResponse, error) {
	return s.repo.GetArticle(ctx, req)
}
