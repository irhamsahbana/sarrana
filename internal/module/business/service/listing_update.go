package service

import (
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	storagemanager "codebase-app/pkg/storage-manager"
	"context"
	"strings"
	"sync"

	"github.com/rs/zerolog/log"
)

func (s *businessService) UpdateListing(ctx context.Context, req *entity.UpdateListingReq) error {
	result, err := s.repo.IsBusinessVerified(ctx, req.UserId)
	if err != nil {
		return err
	}

	if !result.IsVerified {
		return errmsg.NewHttpErrors(403).Message(result.Msg)
	}

	var (
		wg          sync.WaitGroup
		errCustom   = errmsg.NewHttpErrors(400)
		currListing entity.GetListingResp
	)
	wg.Add(5)

	go func() {
		defer wg.Done()
		isTitleSafe, errTitle := s.safeGuard.IsTextSafe(ctx, req.Title)
		if errTitle != nil {
			req.IsSafeGuardError = true
		}
		if !isTitleSafe {
			errCustom.Add("title", "title is not safe")
		}

	}()
	go func() {
		defer wg.Done()
		isDescSafe, errDesc := s.safeGuard.IsTextSafe(ctx, req.Desc)
		if errDesc != nil {
			req.IsSafeGuardError = true
		}

		if !isDescSafe {
			errCustom.Add("description", "description is not safe")
		}
	}()
	go func() {
		defer wg.Done()
		var hashtags strings.Builder
		for _, tag := range req.Hashtags {
			hashtags.WriteString(tag + " ")
		}

		isHashtagsSafe, errHashtags := s.safeGuard.IsTextSafe(ctx, hashtags.String())
		if errHashtags != nil {
			req.IsSafeGuardError = true
		}
		if !isHashtagsSafe {
			errCustom.Add("hashtags", "hashtags is not safe")
		}
	}()
	go func() {
		defer wg.Done()
		if req.Image == "" {
			return
		}

		mymeType, err := storagemanager.CheckBase64SType(&req.Image)
		if err != nil {
			req.RemoveImage()
			log.Error().Err(err).Any("payload", req).Msg("service::UpdateListing - failed to check image type")
			errCustom.Add("image", "failed to check image type")
		}

		allowedTypes := []string{"image/jpeg", "image/png"}
		IsAllowed := storagemanager.IsAllowedMimeType(allowedTypes, mymeType)
		if !IsAllowed {
			req.RemoveImage()
			log.Warn().Any("payload", req).Msg("service::UpdateListing - image type is not allowed. only jpeg and png are allowed")
			errCustom.Add("image", "image type is not allowed. only jpeg and png are allowed")
		}

		err = storagemanager.CheckBase64Size(&req.Image, 1000)
		if err != nil {
			req.RemoveImage()
			log.Warn().Err(err).Any("payload", req).Msg("service::UpdateListing - image size exceeds the maximum allowed limit")
			errCustom.Add("image", "image size exceeds the maximum allowed limit: 250KB")
		}

		isImgSafe, errImg := s.safeGuard.IsImageSafe(ctx, &req.Img)
		if errImg != nil {
			req.IsSafeGuardError = true
		}
		if !isImgSafe {
			errCustom.Add("image", "image is not safe")
		}
	}()
	go func() {
		defer wg.Done()
		embeddedData, errCreateEmbedd := s.mixBread.CreateEmbeddedData(ctx, req.Title+" "+req.Desc)
		if errCreateEmbedd != nil {
			log.Warn().Err(errCustom).Any("payload", req).Msg("service::CreateListing - no embedded data was found")
		}
		req.EmbeddedData = embeddedData
	}()
	wg.Wait()

	if errCustom.HasErrors() {
		req.RemoveImage()
		log.Warn().Err(errCustom).Any("payload", req).Msg("service::UpdateListing - invalid payload")
		return errCustom
	}

	if req.Image != "" {
		var err error

		// get the current listing
		currListing, err = s.repo.GetListing(ctx, &entity.GetListingReq{Id: req.Id, UserId: req.UserId})
		if err != nil {
			return err
		}

		// upload to digitalocena
		filename, fileurl, err := storagemanager.UploadBase64ToDOSpace(ctx, "businesses/listings", &req.Image, 1000)
		if err != nil {
			req.RemoveImage()
			if err == storagemanager.ErrMaxFileSizeExceeded {
				log.Warn().Err(err).Any("payload", req).Msg("service::UpdateListing - image size exceeds the maximum allowed limit")
				errCustom := errmsg.NewHttpErrors(400).Add("image", "image size exceeds the maximum allowed limit: 250KB")
				return errCustom
			}
			log.Error().Err(err).Any("payload", req).Msg("service::UpdateListing - failed to upload image to DOSpace")
			return err
		}

		req.Img = fileurl
		req.ImgFilename = filename
	}

	err = s.repo.UpdateListing(ctx, req)
	if err != nil {
		req.RemoveImage()
		err = storagemanager.DeleteFileFromDOSpace(ctx, req.ImgFilename)
		if err != nil {
			log.Error().Err(err).Any("payload", req).Msg("service::UpdateListing - failed to delete image from DOSpace")
		}

		return err
	}

	if req.Image != "" {
		// delete the current image
		if currListing.ImgFilename != nil {
			req.RemoveImage()
			err = storagemanager.DeleteFileFromDOSpace(ctx, *currListing.ImgFilename)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("service::UpdateListing - failed to delete image from DOSpace")
			}
		}
	}

	return nil
}
