package ports

import (
	"codebase-app/internal/module/article/entity"
	"context"
)

type ArticleRepository interface {
	CreateArticle(ctx context.Context, req *entity.CreateArticleRequest) (entity.CreateArticleResponse, error)
}

type ArticleService interface {
	CreateArticle(ctx context.Context, req *entity.CreateArticleRequest) (entity.CreateArticleResponse, error)
}
