package service

import (
	"codebase-app/internal/module/report/entity"
	"codebase-app/internal/module/report/ports"
	"context"

	integfcm "codebase-app/internal/integration/fcm"
	entfcm "codebase-app/internal/integration/fcm/entity"

	"github.com/rs/zerolog/log"
)

var _ ports.ReportService = &reportService{}

type reportService struct {
	repo     ports.ReportRepository
	notifier integfcm.FCMContract
}

func NewReportService(repo ports.ReportRepository, fcm integfcm.FCMContract) *reportService {
	return &reportService{
		repo:     repo,
		notifier: fcm,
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

func (s *reportService) NotifySuperadmin(ctx context.Context, req *entity.NotifySuperadminRequest) error {
	result, err := s.repo.NotifySuperadmin(ctx, req)
	if err != nil {
		return err
	}

	payload := entfcm.NotifyTopicRequest{
		Topic: entfcm.TOPIC_NOTIFICATION_FOR_SUPERADMIN,
		Title: result.Title,
		Body:  result.Body,
	}

	if result.Link != "" {
		payload.Link = result.Link
	}

	go func() {
		err = s.notifier.SendNotifToTopic(ctx, &payload)
		if err != nil {
			log.Error().Err(err).Any("payload", payload).Msg("service::NotifySuperadmin - failed to send notification")
		}
	}()

	return nil
}
