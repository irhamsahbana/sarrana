package service

import (
	"codebase-app/internal/module/article/entity"
	"codebase-app/internal/module/article/ports"
	"context"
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

func (s *articleService) CreateArticle(ctx context.Context, req *entity.CreateArticleRequest) (entity.CreateArticleResponse, error) {
	return s.repo.CreateArticle(ctx, req)
}
