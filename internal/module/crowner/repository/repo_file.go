package repository

import (
	"codebase-app/internal/infrastructure"
	"codebase-app/internal/module/crowner/domain"
	"codebase-app/internal/module/crowner/dto"
	"codebase-app/pkg"
	"codebase-app/pkg/errmsg"
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/rs/zerolog/log"
)

func (r *crownerRepo) DeleteFile(ctx context.Context, req *dto.DeleteFileRequest) error {
	_, err := r.storage.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(infrastructure.Envs.CrownersStorage.Bucket),
		Key:    aws.String(req.FileName),
	})
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-DeleteFile Error while deleting file")
		return err
	}

	return nil
}

func (r *crownerRepo) UploadFile(ctx context.Context, req *dto.UploadFileRequest) (domain.UploadFileResult, error) {
	var res = domain.UploadFileResult{}

	if req.File == nil {
		return res, errmsg.NewHttpErrors(400, errmsg.WithErrors("file", "file is required."))
	}

	var (
		filename = pkg.SanitizeFilename(req.File.Filename, true)
		uploader = manager.NewUploader(r.storage)
	)

	f, err := req.File.Open()
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UploadFile Error while opening file")
		return res, err
	}
	defer f.Close()

	result, err := uploader.Upload(ctx, &s3.PutObjectInput{
		Bucket: aws.String(infrastructure.Envs.CrownersStorage.Bucket),
		Key:    aws.String(filename),
		Body:   f,
		ACL:    types.ObjectCannedACLPublicRead,
	})
	if err != nil {
		log.Error().Err(err).Any("payload", req).Msg("repository::crownerRepo-UploadFile Error while uploading file")
		return res, err
	}

	res.Filename = filename
	res.Url = result.Location

	return res, nil
}
