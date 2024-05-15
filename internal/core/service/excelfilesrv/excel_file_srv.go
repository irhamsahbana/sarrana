package excelfilesrv

import (
	"codebase-app/internal/core/dto"
	"codebase-app/internal/core/ports"
	"context"

	"github.com/rs/zerolog/log"
)

type ExcelFileService struct {
	repo      ports.ExcelFileRepository
	eventRepo ports.EventRepository
}

func NewExcelFileService(r ports.ExcelFileRepository, e ports.EventRepository) ports.ExcelFileService {
	return &ExcelFileService{repo: r, eventRepo: e}

}

func (s *ExcelFileService) ExcelFileDetail(ctx context.Context, id int64) (*dto.ExcelFileDetailResponse, error) {
	var (
		res *dto.ExcelFileDetailResponse
	)

	excelFile, err := s.repo.FindExcelFileById(ctx, id)
	if err != nil {
		log.Error().Err(err).Msg("service::ExcelFileService-ExcelFileDetail unable to find excel file")
		return nil, err
	}

	res = &dto.ExcelFileDetailResponse{
		Id:            excelFile.Id,
		Name:          excelFile.Name,
		Status:        excelFile.Status,
		ExcelFilePath: excelFile.ExcelFilePath,
		CreatedAt:     excelFile.CreatedAt,
	}

	return res, nil
}

func (s *ExcelFileService) DeleteExcelFile(ctx context.Context, id int64) error {
	_, err := s.repo.FindFailedExcelFileById(ctx, id)
	if err != nil {
		log.Error().Err(err).Msg("service::ExcelFileService-DeleteExcelFile unable to find excel file by id")
		return err
	}

	return s.repo.DeleteExcelFileById(ctx, id)
}

func (s *ExcelFileService) ExcelFileList(ctx context.Context, req *dto.ExcelFileListRequest) ([]*dto.ExcelFileListResponse, *dto.Meta, error) {
	var (
		res = make([]*dto.ExcelFileListResponse, 0)
	)

	excelFiles, meta, err := s.repo.FindExcelFiles(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ExcelFileService-ExcelFileList unable to find excel files")
		return nil, nil, err
	}

	for _, excelFile := range excelFiles {
		res = append(res, &dto.ExcelFileListResponse{
			Id:        excelFile.Id,
			Name:      excelFile.Name,
			Status:    excelFile.Status,
			CreatedAt: excelFile.CreatedAt,
		})
	}

	return res, meta, nil
}

func (s *ExcelFileService) ImportAndSave(ctx context.Context, req *dto.UpsertExcelFileRequest) (*dto.UpsertExcelFileResponse, error) {
	var (
		res = &dto.UpsertExcelFileResponse{}
	)

	url, err := s.repo.SaveExcelFileToStorage(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ExcelFileService-ImportAndSave unable to save excel file to storage")
		return nil, err
	}

	// Create excel file
	_, err = s.repo.CreateExcelFile(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ExcelFileService-ImportAndSave unable to create excel file")
		return nil, err
	}

	// publish to queue
	err = s.eventRepo.PublishExcelProductProcessing(ctx, req.ExcelFileId, req.UserId, url)
	if err != nil {
		log.Err(err).Msg("service::ExcelFileService-ImportAndSave unable to publish excel product processing")
	}

	res.URL = url

	return res, nil
}

func (s *ExcelFileService) ImportAndUpdate(ctx context.Context, id int64, req *dto.UpsertExcelFileRequest) (*dto.UpsertExcelFileResponse, error) {
	var (
		res = &dto.UpsertExcelFileResponse{}
	)

	excelFile, err := s.repo.FindFailedExcelFileById(ctx, id)
	if err != nil {
		log.Error().Err(err).Msg("service::ExcelFileService-ImportAndUpdate unable to find excel file by id")
		return nil, err
	}

	url, err := s.repo.SaveExcelFileToStorage(ctx, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ExcelFileService-ImportAndUpdate unable to save excel file to storage")
		return nil, err
	}

	// publish to queue
	err = s.eventRepo.PublishExcelProductProcessing(ctx, excelFile.Id, excelFile.UserId, url)
	if err != nil {
		log.Err(err).Msg("service::ExcelFileService-ImportAndSave unable to publish excel product processing")
	}

	req.Url = url

	// Update excel file
	_, err = s.repo.UpdateExcelFile(ctx, id, req)
	if err != nil {
		log.Error().Err(err).Msg("service::ExcelFileService-ImportAndUpdate unable to update excel file")
		return nil, err
	}

	res.URL = url

	return res, nil
}
