package ports

import (
	"codebase-app/internal/module/business/entity"
	"context"
)

type AnalyticService interface {
	ClickAnalytics(ctx context.Context, req *entity.ClickAnalyticsReq) error
}

type AnalyticRepository interface {
	ClickAnalytics(ctx context.Context, req *entity.ClickAnalyticsReq) error
}
