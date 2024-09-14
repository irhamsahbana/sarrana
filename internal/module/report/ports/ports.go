package ports

import (
	"codebase-app/internal/module/report/entity"
	"context"
)

type ReportRepository interface {
	GetReportReasons(ctx context.Context) ([]entity.ReportReason, error)
	CreateReport(ctx context.Context, req *entity.CreateReportRequest) error

	// Admin
	GetReports(ctx context.Context, req *entity.GetReportsRequest) (entity.GetReportsResponse, error)
	GetReport(ctx context.Context, req *entity.GetReportRequest) (entity.GetReportResponse, error)
	TakeActionReport(ctx context.Context, req *entity.TakeActionReportRequest) error
	NotifySuperadmin(ctx context.Context, req *entity.NotifySuperadminRequest) (entity.NotifySuperadminResult, error)
}

type ReportService interface {
	GetReportReasons(ctx context.Context) ([]entity.ReportReason, error)
	CreateReport(ctx context.Context, req *entity.CreateReportRequest) error

	// Admin
	GetReports(ctx context.Context, req *entity.GetReportsRequest) (entity.GetReportsResponse, error)
	GetReport(ctx context.Context, req *entity.GetReportRequest) (entity.GetReportResponse, error)
	TakeActionReport(ctx context.Context, req *entity.TakeActionReportRequest) error
	NotifySuperadmin(ctx context.Context, req *entity.NotifySuperadminRequest) error
}
