package service

import (
	integMixBread "codebase-app/internal/integration/mixbread"
	integSafeGuard "codebase-app/internal/integration/service-safe-guard"
	integStripe "codebase-app/internal/integration/stripe"
	stripeEnt "codebase-app/internal/integration/stripe/entity"
	"codebase-app/internal/module/business/entity"
	"codebase-app/internal/module/business/ports"
	"codebase-app/pkg/errmsg"
	storagemanager "codebase-app/pkg/storage-manager"
	"strings"

	// "encoding/json"
	"strconv"
	"sync"

	"context"

	"github.com/rs/zerolog/log"
	// "github.com/stripe/stripe-go/v81"
)

var _ ports.BusinessService = &businessService{}

type businessService struct {
	repo      ports.BusinessRepository
	stripeInt integStripe.StripeIntegrationContract
	safeGuard integSafeGuard.ServiceSafeGuard
	mixBread  integMixBread.ServiceMixBread
}

func NewBusinessService(
	repo ports.BusinessRepository,
	s integStripe.StripeIntegrationContract,
	sf integSafeGuard.ServiceSafeGuard,
	mb integMixBread.ServiceMixBread,
) *businessService {
	return &businessService{
		repo:      repo,
		stripeInt: s,
		safeGuard: sf,
		mixBread:  mb,
	}
}

func (s *businessService) RegisterPersonal(ctx context.Context, req *entity.RegisterPersonalReq) error {
	result, err := s.repo.RegisterPersonal(ctx, req)
	if err != nil {
		return err
	}

	err = s.repo.PublishEmailVerification(ctx, result.Email, result.Token)
	if err != nil {
		return err
	}

	return nil
}

func (s *businessService) RegisterCompany(ctx context.Context, req *entity.RegisterCompanyReq) error {
	filename, fileurl, err := storagemanager.UploadBase64ToDOSpace(ctx, "businesses", &req.BusinessLicense, 5000)
	if err != nil {
		req.RemoveBusinessLicense()
		if err == storagemanager.ErrMaxFileSizeExceeded {
			log.Warn().Err(err).Any("payload", req).Msg("service::RegisterCompany - business license size exceeds the maximum allowed limit")
			errCustom := errmsg.NewHttpErrors(400).Add("business_license", "business license size exceeds the maximum allowed limit: 5MB")
			return errCustom
		}
		log.Error().Err(err).Any("payload", req).Msg("service::RegisterCompany - failed to upload business license to DOSpace")
		return err
	}
	req.BLFilename = filename
	req.BLURL = fileurl

	result, err := s.repo.RegisterCompany(ctx, req)
	if err != nil {
		return err
	}

	err = s.repo.PublishEmailVerification(ctx, result.Email, result.Token)
	if err != nil {
		return err
	}

	return nil
}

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
		sizeLimit = 250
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

func (s *businessService) GetServices(ctx context.Context, req *entity.GetServicesReq) ([]entity.Service, error) {
	return s.repo.GetServices(ctx, req)
}

func (s *businessService) GetPlans(ctx context.Context) ([]entity.Plan, error) {
	return s.repo.GetPlans(ctx)
}

func (s *businessService) GetPlansDuration(ctx context.Context) ([]entity.PlanDuration, error) {
	return s.repo.GetPlansDuration(ctx)
}

func (s *businessService) GetProfile(ctx context.Context, userId string) (entity.Profile, error) {
	return s.repo.GetProfile(ctx, userId)
}

func (s *businessService) GetCredits(ctx context.Context, userId string) (*int64, error) {
	return s.repo.GetCredits(ctx, userId)
}

func (s *businessService) UpdateProfile(ctx context.Context, req *entity.UpdateProfileReq) error {
	return s.repo.UpdateProfile(ctx, req)
}

func (s *businessService) CreateListing(ctx context.Context, req *entity.CreateListingReq) (any, error) {
	// check if the user has enough credits
	err := s.repo.IsBusinessVerified(ctx, req.UserId)
	if err != nil {
		return nil, err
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

		err = storagemanager.CheckBase64Size(&req.Img, 250)
		if err != nil {
			req.RemoveImage()
			log.Warn().Err(err).Any("payload", req).Msg("service::CreateListing - image size exceeds the maximum allowed limit")
			errCustom.Add("image", "image size exceeds the maximum allowed limit: 250KB")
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
		if !req.IsDirect {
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
	filename, fileurl, err := storagemanager.UploadBase64ToDOSpace(ctx, "businesses/listings", &req.Img, 250)
	if err != nil {
		if err == storagemanager.ErrMaxFileSizeExceeded {
			req.RemoveImage()
			log.Warn().Err(err).Any("payload", req).Msg("service::CreateListing - image size exceeds the maximum allowed limit")
			errCustom := errmsg.NewHttpErrors(400).Add("image", "image size exceeds the maximum allowed limit: 250KB")
			return nil, errCustom
		}
		log.Error().Err(err).Any("payload", req).Msg("service::CreateListing - failed to upload image to DOSpace")
		return nil, err
	}

	req.ImgURL = fileurl
	req.ImgFilename = filename
	if !req.IsDirect {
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
				ProductPriceInCent: int64(100 * result.Price),
			},
		}

		for _, booster := range result.Boosters {
			items = append(items, stripeEnt.Item{
				Productname:        booster.Name,
				Qty:                1,
				ProductPriceInCent: int64(100 * booster.Price),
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

func (s *businessService) RepublishListing(ctx context.Context, req *entity.RepublishListingReq) (any, error) {
	err := s.repo.IsBusinessVerified(ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	if !req.IsDirect {
		err = s.repo.RepublishListingWithCredits(ctx, req)
		if err != nil {
			return nil, err
		}

		return nil, nil
	} else {
		var resp entity.BuyPlanResp

		result, err := s.repo.RepublishListingDirectly(ctx, req)
		if err != nil {
			return nil, err
		}

		items := []stripeEnt.Item{
			{
				Productname:        result.Name,
				Qty:                1,
				ProductPriceInCent: int64(100 * result.Price),
			},
		}

		for _, booster := range result.Boosters {
			items = append(items, stripeEnt.Item{
				Productname:        booster.Name,
				Qty:                1,
				ProductPriceInCent: int64(100 * booster.Price),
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

func (s *businessService) GetListings(ctx context.Context, req *entity.GetListingsReq) (entity.GetListingsResp, error) {
	return s.repo.GetListings(ctx, req)
}

func (s *businessService) GetListing(ctx context.Context, req *entity.GetListingReq) (entity.GetListingResp, error) {
	return s.repo.GetListing(ctx, req)
}

func (s *businessService) GetListingHistories(ctx context.Context, req *entity.GetListingHistoriesReq) (entity.GetListingHistoriesResp, error) {
	return s.repo.GetListingHistories(ctx, req)
}

func (s *businessService) GetListingInterests(ctx context.Context, req *entity.GetListingInterestReq) (entity.GetListingInterestResp, error) {
	return s.repo.GetListingInterests(ctx, req)
}

func (s *businessService) GetInterestedListings(ctx context.Context, req *entity.GetInterestedListingsReq) (entity.GetInterestedListingsResp, error) {
	return s.repo.GetInterestedListings(ctx, req)
}

func (s *businessService) DeleteListing(ctx context.Context, req *entity.DeleteListingReq) error {
	return s.repo.DeleteListing(ctx, req)
}

func (s *businessService) UpdateListing(ctx context.Context, req *entity.UpdateListingReq) error {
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

		err = storagemanager.CheckBase64Size(&req.Image, 250)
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
		filename, fileurl, err := storagemanager.UploadBase64ToDOSpace(ctx, "businesses/listings", &req.Image, 250)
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

	err := s.repo.UpdateListing(ctx, req)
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

// func (s *businessService) GetCommercials(ctx context.Context, req *entity.GetCommercialsReq) (entity.GetCommercialsRes, error) {
// 	return s.repo.GetCommercials(ctx, req)
// }

// func (s *businessService) GetCommercial(ctx context.Context, req *entity.GetCommercialReq) (entity.GetCommercialRes, error) {
// 	return s.repo.GetCommercial(ctx, req)
// }

func (s *businessService) BuyPlan(ctx context.Context, req *entity.BuyPlanReq) (entity.BuyPlanResp, error) {
	var resp entity.BuyPlanResp
	result, err := s.repo.BuyPlan(ctx, req)
	if err != nil {
		return resp, err
	}

	items := []stripeEnt.Item{
		{
			Productname:        result.Name,
			Qty:                req.Qty,
			ProductPriceInCent: int64(100 * result.Price),
		},
	}

	metadata := map[string]string{
		"payment_id": result.PaymentId,
	}

	session, err := s.stripeInt.CreateCheckoutSession(ctx, result.UserEmail, items, metadata)
	if err != nil {
		return resp, err
	}

	resp.Url = session.URL

	return resp, nil
}

func (s *businessService) RateBusiness(ctx context.Context, req *entity.RateBusinessReq) error {
	return s.repo.RateBusiness(ctx, req)
}

func (s *businessService) CalculateListing(ctx context.Context, req *entity.CalculateListingReq) (entity.CalculateListingResp, error) {
	return s.repo.CalculateListing(ctx, req)
}
