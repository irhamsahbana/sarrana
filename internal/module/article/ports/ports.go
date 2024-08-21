package ports

import (
	"codebase-app/internal/module/article/entity"
	"context"
)

type ArticleRepository interface {
	CreateArticle(ctx context.Context, req *entity.CreateArticleRequest) (entity.UpsertArticleResponse, error)
	DeleteArticle(ctx context.Context, req *entity.ArticleByIdRequest) error
	GetArticles(ctx context.Context, req *entity.GetArticlesRequest) (entity.GetArticlesResponse, error)
	GetArticle(ctx context.Context, req *entity.ArticleByIdRequest) (entity.GetArticleResponse, error)
}

type ArticleService interface {
	CreateArticle(ctx context.Context, req *entity.CreateArticleRequest) (entity.UpsertArticleResponse, error)
	DeleteArticle(ctx context.Context, req *entity.ArticleByIdRequest) error
	GetArticles(ctx context.Context, req *entity.GetArticlesRequest) (entity.GetArticlesResponse, error)
	GetArticle(ctx context.Context, req *entity.ArticleByIdRequest) (entity.GetArticleResponse, error)
}
