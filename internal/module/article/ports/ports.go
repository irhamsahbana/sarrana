package ports

import (
	"codebase-app/internal/module/article/entity"
	"context"
)

type ArticleRepository interface {
	GetArticleCategories(ctx context.Context) ([]entity.ArticleCategories, error)
	CreateArticle(ctx context.Context, req *entity.CreateArticleRequest) (entity.UpsertArticleResponse, error)
	DeleteArticle(ctx context.Context, req *entity.DeleteArticleRequest) error
	GetArticles(ctx context.Context, req *entity.GetArticlesRequest) (entity.GetArticlesResponse, error)
	GetArticle(ctx context.Context, req *entity.ArticleByIdRequest) (entity.GetArticleResponse, error)
	GetArticleResult(ctx context.Context, req *entity.ArticleByIdRequest) (entity.ArticleResult, error)
	UpdateArticle(ctx context.Context, req *entity.UpdateArticleRequest) (entity.UpsertArticleResponse, error)
}

type ArticleService interface {
	GetArticleCategories(ctx context.Context) ([]entity.ArticleCategories, error)
	CreateArticle(ctx context.Context, req *entity.CreateArticleRequest) (entity.UpsertArticleResponse, error)
	DeleteArticle(ctx context.Context, req *entity.DeleteArticleRequest) error
	GetArticles(ctx context.Context, req *entity.GetArticlesRequest) (entity.GetArticlesResponse, error)
	GetArticle(ctx context.Context, req *entity.ArticleByIdRequest) (entity.GetArticleResponse, error)
	UpdateArticle(ctx context.Context, req *entity.UpdateArticleRequest) (entity.UpsertArticleResponse, error)
}
