package service

import (
	"codebase-app/internal/module/report/entity"
	"codebase-app/internal/module/report/ports"
	"context"
)

var _ ports.ReportService = &reportService{}

type reportService struct {
	repo ports.ReportRepository
}

func NewReportService(repo ports.ReportRepository) *reportService {
	return &reportService{
		repo: repo,
	}
}

func (s *reportService) GetReportReasons(ctx context.Context) ([]entity.ReportReason, error) {
	result, err := s.repo.GetReportReasons(ctx)
	if err != nil {
		return nil, err
	}

	other := entity.ReportReason{
		Id:    "-",
		Label: "Other",
	}
	result = append(result, other)

	return result, nil
}

func (s *reportService) CreateReport(ctx context.Context, req *entity.CreateReportRequest) error {
	return s.repo.CreateReport(ctx, req)
}

func (r *reportService) GetReports(ctx context.Context, req *entity.GetReportsRequest) (entity.GetReportsResponse, error) {
	return r.repo.GetReports(ctx, req)
}

func (r *reportService) GetReport(ctx context.Context, req *entity.GetReportRequest) (entity.GetReportResponse, error) {
	return r.repo.GetReport(ctx, req)
}

func (r *reportService) TakeActionReport(ctx context.Context, req *entity.TakeActionReportRequest) error {
	return r.repo.TakeActionReport(ctx, req)
}
