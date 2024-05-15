package pg

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"codebase-app/internal/core/ports"
	"codebase-app/internal/infrastructure"
	pkg "codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

type ExcelFileRepository struct {
	db      *sqlx.DB
	storage *s3.Client
}

func NewExcelProductRepository() ports.ExcelFileRepository {
	return &ExcelFileRepository{
		db:      adapter.Adapters.VenatronicsPostgres,
		storage: adapter.Adapters.ExcelProductStorage,
	}
}

func (r *ExcelFileRepository) FindExcelFileById(ctx context.Context, id int64) (*domain.ExcelFile, error) {
	query := `SELECT * FROM excel_files WHERE id = $1`

	var excelFile domain.ExcelFile

	err := r.db.GetContext(ctx, &excelFile, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errmsg.NewHttpErrors(http.StatusNotFound, "id", "excel file not found.")
		}
		log.Error().Err(err).Msg("repository::ExcelFileRepository-FindExcelFileById - Error while executing query")
		return nil, err
	}

	return &excelFile, nil
}

func (r *ExcelFileRepository) FindFailedExcelFileById(ctx context.Context, id int64) (*domain.ExcelFile, error) {
	query := `SELECT * FROM excel_files WHERE id = $1 AND status = 'failed'`

	var excelFile domain.ExcelFile

	err := r.db.GetContext(ctx, &excelFile, query, id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errmsg.NewHttpErrors(http.StatusNotFound, "id", "excel file not found or status is not failed.")
		}
		log.Error().Err(err).Msg("repository::ExcelFileRepository-FindExcelFileById - Error while executing query")
		return nil, err
	}

	return &excelFile, nil
}

func (r *ExcelFileRepository) DeleteExcelFileById(ctx context.Context, id int64) error {
	now := time.Now().UTC()

	if _, err := r.FindExcelFileById(ctx, id); err != nil {
		return err
	}

	query := `UPDATE excel_files SET deleted_at = $1 WHERE id = $2 AND deleted_at IS NULL`

	err := r.db.QueryRowx(query, now, id).Err()
	if err != nil {
		log.Error().Err(err).Msg("repository::ExcelFileRepository-DeleteExcelFileById - Error while executing query")
		return err
	}

	return nil
}

func (r *ExcelFileRepository) FindExcelFiles(ctx context.Context, req *dto.ExcelFileListRequest) ([]*domain.ExcelFile, *dto.Meta, error) {
	type SelectedExcelFile struct {
		Total     int64     `db:"total"`
		Id        int64     `db:"id"`
		Name      string    `db:"name"`
		Status    string    `db:"status"`
		CreatedAt time.Time `db:"created_at"`
	}

	var (
		excelFiles         = make([]*domain.ExcelFile, 0)
		selectedExcelFiles = make([]*SelectedExcelFile, 0)
		query              string
		sortBy             string
		offset             = (req.Page - 1) * req.Paginate
		args               = make(map[string]interface{}, 0)
		meta               = &dto.Meta{}
	)

	meta.Paginate = req.Paginate
	meta.Page = req.Page

	args["limit"] = meta.Paginate
	args["offset"] = offset
	args["sort_type"] = req.SortType

	switch {
	case req.SortBy == "name":
		args["sort_by"] = "name"
		sortBy = "name"
	case req.SortBy == "status":
		args["sort_by"] = "status"
		sortBy = "status"
	default:
		args["sort_by"] = "created_at"
		sortBy = "created_at"
	}

	query = `
		SELECT
			count(*) OVER() AS total,
			id,
			name,
			status,
			created_at
		FROM
			excel_files
		WHERE
			deleted_at IS NULL
	`

	if req.Status != "all" {
		query += ` AND status = :status `
		args["status"] = req.Status
	}

	query += ` ORDER BY ` + sortBy + ` ` + req.SortType + ` LIMIT :limit OFFSET :offset`

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::ExcelFileRepository-FindExcelFiles - Error while preparing query")
		return nil, nil, err
	}
	defer nstmt.Close()

	if err = nstmt.SelectContext(ctx, &selectedExcelFiles, args); err != nil {
		log.Error().Err(err).Msg("repository::ExcelFileRepository-FindExcelFiles - Error while executing query")
		return nil, nil, err
	}

	for _, selectedExcelFile := range selectedExcelFiles {
		excelFiles = append(excelFiles, &domain.ExcelFile{
			Id:        selectedExcelFile.Id,
			Name:      selectedExcelFile.Name,
			Status:    selectedExcelFile.Status,
			CreatedAt: selectedExcelFile.CreatedAt,
		})
	}

	if len(excelFiles) == 0 {
		meta.TotalData = 0
	} else {
		meta.TotalData = selectedExcelFiles[0].Total
		meta.TotalPage = meta.CountTotalPage()
	}

	return excelFiles, meta, nil
}

func (r *ExcelFileRepository) SaveExcelFileToStorage(ctx context.Context, req *dto.UpsertExcelFileRequest) (url string, err error) {
	f, err := req.File.Open()
	if err != nil {
		log.Error().Err(err).Msg("repository::storage::excel_product_repository - Error while opening file")
		return "", err
	}

	defer func() {
		if err := f.Close(); err != nil {
			log.Error().Err(err).Msg("repository::storage::excel_product_repository - Error while closing file")
		}
	}()

	// Save file to storage
	uploader := manager.NewUploader(r.storage)
	filename := pkg.SanitizeFilename(req.File.Filename, true)
	result, err := uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket: aws.String(infrastructure.Envs.ExcelProductStorage.Bucket),
		Key:    aws.String(filename),
		Body:   f,
		ACL:    types.ObjectCannedACLPublicRead,
	})

	if err != nil {
		log.Error().Err(err).Msg("repository::storage::excel_product_repository - Error while uploading file")
		return "", err
	}

	req.Filename = filename
	req.Url = result.Location

	return result.Location, nil
}

func (r *ExcelFileRepository) CreateExcelFile(ctx context.Context, req *dto.UpsertExcelFileRequest) (*domain.ExcelFile, error) {
	var (
		filename      string = pkg.SanitizeFilename(req.Filename, true)
		UserId        int64  = req.UserId
		ExcelFilePath string = req.Url
	)

	var (
		Id        int64
		excelFile = &domain.ExcelFile{
			Name:          filename,
			UserId:        UserId,
			ExcelFilePath: ExcelFilePath,
		}
	)

	query := `INSERT INTO excel_files (name, user_id, excel_file_path, status) VALUES (:name, :user_id, :excel_file_path, 'failed') RETURNING id`

	// checking nil value
	if req == nil {
		return nil, errmsg.NewHttpErrors(http.StatusBadRequest, "request", "request is nil")
	}

	if r.db == nil {
		return nil, errmsg.NewHttpErrors(http.StatusInternalServerError, "database", "database is nil")
	}

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::ExcelFileRepository-CreateExcelFile - Error while preparing query")
		return nil, err
	}
	defer nstmt.Close()

	if err = nstmt.GetContext(ctx, &Id, excelFile); err != nil {
		log.Error().Err(err).Msg("repository::ExcelFileRepository-CreateExcelFile - Error while executing query")
		return nil, err
	}

	excelFile.Id = Id
	req.ExcelFileId = Id

	return excelFile, nil
}

func (r *ExcelFileRepository) UpdateExcelFile(ctx context.Context, id int64, req *dto.UpsertExcelFileRequest) (*domain.ExcelFile, error) {
	type argsData struct {
		Id            int64  `db:"id"`
		Name          string `db:"name"`
		UserId        int64  `db:"user_id"`
		ExcelFilePath string `db:"excel_file_path"`
	}

	args := &argsData{
		Id:            id,
		Name:          req.Filename,
		UserId:        req.UserId,
		ExcelFilePath: req.Url,
	}
	query := `
		UPDATE excel_files
		SET
			name = :name,
			user_id = :user_id,
			excel_file_path = :excel_file_path,
			status = 'processing'
		WHERE
			id = :id
	`

	nstmt, err := r.db.PrepareNamedContext(ctx, query)
	if err != nil {
		log.Error().Err(err).Msg("repository::ExcelFileRepository-UpdateExcelFile - Error while preparing query")
		return nil, err
	}
	defer nstmt.Close()

	_, err = nstmt.ExecContext(ctx, args)
	if err != nil {
		log.Error().Err(err).Msg("repository::ExcelFileRepository-UpdateExcelFile - Error while executing query")
		return nil, err
	}

	return r.FindExcelFileById(ctx, id)
}
