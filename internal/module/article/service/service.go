package service

import "codebase-app/internal/module/article/ports"

var _ ports.ArticleService = &articleService{}

type articleService struct {
	repo ports.ArticleRepository
}

func NewArticleService(repo ports.ArticleRepository) *articleService {
	return &articleService{
		repo: repo,
	}
}
