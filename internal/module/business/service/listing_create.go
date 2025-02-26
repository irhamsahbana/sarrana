package service

import (
	stripeEnt "codebase-app/internal/integration/stripe/entity"
	"codebase-app/internal/module/business/entity"
	"codebase-app/pkg/errmsg"
	storagemanager "codebase-app/pkg/storage-manager"
	"context"
	"strconv"
	"strings"
	"sync"

	"github.com/rs/zerolog/log"
	"github.com/shopspring/decimal"
)

func (s *businessService) CreateListing(ctx context.Context, req *entity.CreateListingReq) (any, error) {
	result, err := s.repo.IsBusinessVerified(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	if !result.IsVerified {
		return nil, errmsg.NewHttpErrors(403).Message(result.Msg)
	}

	var (
		wg        sync.WaitGroup
		errCustom = errmsg.NewHttpErrors(400)
	)
	wg.Add(7)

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
		isDescSafe, errDesc := s.safeGuard.IsTextSafe(ctx, req.Description)
		if errDesc != nil {
			req.IsSafeGuardError = true
		}

		if !isDescSafe {
			errCustom.Add("description", "description is not safe")
		}
	}()
	go func(req *entity.CreateListingReq) {
		defer wg.Done()
		mymetype, err := storagemanager.CheckBase64SType(&req.Img)
		if err != nil {
			req.RemoveImage()
			log.Error().Err(err).Any("payload", req).Msg("service::CreateListing - failed to check image type")
			errCustom.Add("image", "failed to check image type")
		}

		allowedTypes := []string{"image/jpeg", "image/png"}
		IsAllowed := storagemanager.IsAllowedMimeType(allowedTypes, mymetype)
		if !IsAllowed {
			req.RemoveImage()
			log.Warn().Any("payload", req).Msg("service::CreateListing - image type is not allowed. only jpeg and png are allowed")
			errCustom.Add("image", "image type is not allowed. only jpeg and png are allowed")
		}

		err = storagemanager.CheckBase64Size(&req.Img, 1000)
		if err != nil {
			req.RemoveImage()
			log.Warn().Err(err).Any("payload", req).Msg("service::CreateListing - image size exceeds the maximum allowed limit")
			errCustom.Add("image", "image size exceeds the maximum allowed limit: 1000KB")
		}

		isImgSafe, errImg := s.safeGuard.IsImageSafe(ctx, &req.Img)
		if errImg != nil {
			req.IsSafeGuardError = true
		}
		if !isImgSafe {
			errCustom.Add("image", "image is not safe")
		}
	}(req)
	go func() {
		defer wg.Done()
		errDuration := s.repo.IsDurationExist(ctx, req.Duration)
		if errDuration != nil {
			errCustom.Add("duration", "duration is not exist")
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
		if req.IsDirect == nil || !*req.IsDirect {
			err := s.repo.IsCreditsSufficient(ctx, req)
			if err != nil {
				errCustom.Add("credits", "insufficient credits").SetCode(403).Message("Insufficient credits")
			}
		}
	}()
	go func() {
		defer wg.Done()
		embeddedData, errCreateEmbedd := s.mixBread.CreateEmbeddedData(ctx, req.Title+" "+req.Description)
		if errCreateEmbedd != nil {
			log.Warn().Err(errCustom).Any("payload", req).Msg("service::CreateListing - no embedded data was found")
		}
		req.EmbeddedData = embeddedData
	}()
	wg.Wait()

	if errCustom.HasErrors() {
		req.RemoveImage()
		log.Warn().Err(errCustom).Any("payload", req).Msg("service::CreateListing - invalid payload")
		return nil, errCustom
	}

	// upload to digitalocean
	filename, fileurl, err := storagemanager.UploadBase64ToDOSpace(ctx, "businesses/listings", &req.Img, 1000)
	if err != nil {
		req.RemoveImage()
		if err == storagemanager.ErrMaxFileSizeExceeded {
			log.Warn().Err(err).Any("payload", req).Msg("service::CreateListing - image size exceeds the maximum allowed limit")
			errCustom := errmsg.NewHttpErrors(400).Add("image", "image size exceeds the maximum allowed limit: 1000KB")
			return nil, errCustom
		}
		log.Error().Err(err).Any("payload", req).Msg("service::CreateListing - failed to upload image to DOSpace")
		return nil, err
	}

	req.ImgURL = fileurl
	req.ImgFilename = filename
	if req.IsDirect == nil {
		_, err := s.repo.CreateListingAsDraft(ctx, req)
		if err != nil {
			return nil, err
		}
		return nil, nil
	} else if !*req.IsDirect {
		err := s.repo.CreateListingWithCredits(ctx, req)
		if err != nil {
			return nil, err
		}
		return nil, nil
	} else {
		var resp entity.BuyPlanResp
		result, err := s.repo.CreateListingDirectly(ctx, req)
		if err != nil {
			return nil, err
		}

		items := []stripeEnt.Item{
			{
				Productname:        result.Name,
				Qty:                1,
				ProductPriceInCent: result.Price.RoundCeil(2).Mul(decimal.NewFromInt(100)).IntPart(),
			},
		}

		for _, booster := range result.Boosters {
			items = append(items, stripeEnt.Item{
				Productname:        booster.Name,
				Qty:                1,
				ProductPriceInCent: booster.Price.RoundCeil(2).Mul(decimal.NewFromInt(100)).IntPart(),
			})
		}

		if result.TaxAmount != nil {
			items = append(items, stripeEnt.Item{
				Productname:        result.TaxAmount.Name,
				Qty:                1,
				ProductPriceInCent: result.TaxAmount.Price,
			})
		}

		metadata := map[string]string{
			"payment_id": result.PaymentId,
			"listing_id": result.ListingId,
			"duration":   strconv.Itoa(int(result.Duration)),
		}

		session, err := s.stripeInt.CreateCheckoutSession(ctx, result.UserEmail, items, metadata)
		if err != nil {
			return nil, err
		}

		resp.Url = session.URL
		return resp, nil
	}
}
