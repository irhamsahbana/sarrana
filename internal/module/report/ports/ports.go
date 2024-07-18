package ports

import (
	"codebase-app/internal/module/report/entity"
	"context"
)

type ReportRepository interface {
	GetReportReasons(ctx context.Context) ([]entity.ReportReason, error)
	CreateReport(ctx context.Context, req *entity.CreateReportRequest) error
}

type ReportService interface {
	GetReportReasons(ctx context.Context) ([]entity.ReportReason, error)
	CreateReport(ctx context.Context, req *entity.CreateReportRequest) error
}
