package ports

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"
)

type ExcelFileService interface {
	ImportAndSave(ctx context.Context, req *dto.UpsertExcelFileRequest) (*dto.UpsertExcelFileResponse, error)
	ImportAndUpdate(ctx context.Context, id int64, req *dto.UpsertExcelFileRequest) (*dto.UpsertExcelFileResponse, error)
	ExcelFileList(ctx context.Context, req *dto.ExcelFileListRequest) ([]*dto.ExcelFileListResponse, *dto.Meta, error)
	ExcelFileDetail(ctx context.Context, id int64) (*dto.ExcelFileDetailResponse, error)
	DeleteExcelFile(ctx context.Context, id int64) error
}

type ExcelFileRepository interface {
	FindExcelFiles(ctx context.Context, req *dto.ExcelFileListRequest) ([]*domain.ExcelFile, *dto.Meta, error)
	CreateExcelFile(ctx context.Context, req *dto.UpsertExcelFileRequest) (*domain.ExcelFile, error)
	UpdateExcelFile(ctx context.Context, id int64, req *dto.UpsertExcelFileRequest) (*domain.ExcelFile, error)
	FindExcelFileById(ctx context.Context, id int64) (*domain.ExcelFile, error)
	FindFailedExcelFileById(ctx context.Context, id int64) (*domain.ExcelFile, error)
	DeleteExcelFileById(ctx context.Context, id int64) error

	SaveExcelFileToStorage(ctx context.Context, req *dto.UpsertExcelFileRequest) (url string, err error)
}
