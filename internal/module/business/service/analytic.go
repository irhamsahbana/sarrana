package service

import (
	"codebase-app/internal/module/business/entity"
	"context"
)

func (s *businessService) ClickAnalytics(ctx context.Context, req *entity.ClickAnalyticsReq) error {
	return s.repo.ClickAnalytics(ctx, req)
}
