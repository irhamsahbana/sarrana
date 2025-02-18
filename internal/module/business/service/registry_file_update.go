package service

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	storagemanager "codebase-app/pkg/storage-manager"
	"context"

	"github.com/rs/zerolog/log"
)

func (s *businessService) UpdateRegistryFile(ctx context.Context, req *entity.UpdateRegistryFileReq) error {
	var (
		dir       string
		sizeLimit int
	)

	isCompany, err := s.repo.IsBusinessCompany(ctx, req.UserId)
	if err != nil {
		return err
	}

	if !isCompany && (req.DocType == "license" || req.DocType == "document") {
		req.RemoveFile()
		log.Warn().Any("payload", req).Msg("service::UpdateRegistryFile - only company can upload license file or document")
		return errmsg.NewHttpErrors(403).Message("Only company can upload license file or document")
	}

	fType, err := storagemanager.CheckBase64SType(&req.File)
	if err != nil {
		req.RemoveFile()
		log.Error().Err(err).Any("payload", req).Msg("service::UpdateRegistryFile - failed to check file type")
	}
	req.FileType = fType

	switch req.DocType {
	case "license":
		dir = "businesses"
		sizeLimit = 5000
		if fType != "application/pdf" {
			req.RemoveFile()
			log.Warn().Any("payload", req).Msg("service::UpdateRegistryFile - file type is not allowed. only pdf is allowed")
			return errmsg.NewHttpErrors(400).Add("file", "file type is not allowed. only pdf is allowed")
		}
	case "document":
		dir = "businesses"
		sizeLimit = 5000
		if fType != "application/pdf" {
			req.RemoveFile()
			log.Warn().Any("payload", req).Msg("service::UpdateRegistryFile - file type is not allowed. only pdf is allowed")
			return errmsg.NewHttpErrors(400).Add("file", "file type is not allowed. only pdf is allowed")
		}
	case "image":
		dir = "businesses"
		sizeLimit = 1000
		if fType != "image/jpeg" && fType != "image/png" {
			req.RemoveFile()
			log.Warn().Any("payload", req).Msg("service::UpdateRegistryFile - file type is not allowed. only jpeg and png are allowed")
			return errmsg.NewHttpErrors(400).Add("file", "file type is not allowed. only jpeg and png are allowed")
		}
	}

	filename, fileurl, err := storagemanager.UploadBase64ToDOSpace(ctx, dir, &req.File, sizeLimit)
	if err != nil {
		req.RemoveFile()
		if err == storagemanager.ErrMaxFileSizeExceeded {
			req.RemoveFile()
			log.Warn().Err(err).Any("payload", req).Msg("service::UpdateRegistryFile - file size exceeds the maximum allowed limit")
			return errmsg.NewHttpErrors(400).Add("file", "file size exceeds the maximum allowed limit")
		}
		log.Error().Err(err).Any("payload", req).Msg("service::UpdateRegistryFile - failed to upload file to DOSpace")
		return err
	}

	req.Filename = filename
	req.URL = fileurl

	err = s.repo.UpdateRegistryFile(ctx, req)
	if err != nil {
		return err
	}

	if req.OldFilename != nil {
		err = storagemanager.DeleteFileFromDOSpace(ctx, *req.OldFilename)
		if err != nil {
			req.RemoveFile()
			log.Error().Err(err).Any("payload", req).Msg("service::UpdateRegistryFile - failed to delete file from DOSpace")
		}
	}

	return nil
}
