package service

import (
	integSafeGuard "codebase-app/internal/integration/service-safe-guard"
	integStripe "codebase-app/internal/integration/stripe"
	stripeEnt "codebase-app/internal/integration/stripe/entity"
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"codebase-app/pkg/errmsg"
	storagemanager "codebase-app/pkg/storage-manager"
	"encoding/json"
	"strconv"
	"sync"

	"context"

	"github.com/rs/zerolog/log"
	"github.com/stripe/stripe-go/v81"
)

var _ ports.CommercialService = &commercialService{}

type commercialService struct {
	repo      ports.CommercialRepository
	stripeInt integStripe.StripeIntegrationContract
	safeGuard integSafeGuard.ServiceSafeGuard
}

func NewCommercialService(
	repo ports.CommercialRepository,
	s integStripe.StripeIntegrationContract,
	sf integSafeGuard.ServiceSafeGuard,
) *commercialService {
	return &commercialService{
		repo:      repo,
		stripeInt: s,
		safeGuard: sf,
	}
}

func (s *commercialService) RegisterCommercial(ctx context.Context, req *entity.RegisterCommercialReq) error {
	result, err := s.repo.RegisterCommercial(ctx, req)
	if err != nil {
		return err
	}

	err = s.repo.PublishEmailVerification(ctx, result.Email, result.Token)
	if err != nil {
		return err
	}

	return nil
}

func (s *commercialService) GetCommercialServices(ctx context.Context, req *entity.GetCommercialServicesReq) ([]entity.CommercialService, error) {
	return s.repo.GetCommercialServices(ctx, req)
}

func (s *commercialService) GetCommercialPlans(ctx context.Context) ([]entity.CommercialPlan, error) {
	return s.repo.GetCommercialPlans(ctx)
}

func (s *commercialService) GetCommercialPlansDuration(ctx context.Context) ([]entity.CommercialPlanDuration, error) {
	return s.repo.GetCommercialPlansDuration(ctx)
}

func (s *commercialService) GetCommercialProfile(ctx context.Context, userId string) (entity.CommercialProfile, error) {
	return s.repo.GetCommercialProfile(ctx, userId)
}

func (s *commercialService) GetCommercialCredits(ctx context.Context, userId string) (*int64, error) {
	return s.repo.GetCommercialCredits(ctx, userId)
}

func (s *commercialService) UpdateCommercialProfile(ctx context.Context, req *entity.UpdateCommProfileReq) error {
	if req.Img != "" {
		// get the current profile
		currProfile, err := s.repo.GetCommercialProfile(ctx, req.UserId)
		if err != nil {
			return err
		}

		// upload to digitalocena
		filename, fileurl, err := storagemanager.UploadBase64ToDOSpace(ctx, "commercials", req.Img, 250)
		if err != nil {
			req.RemoveImage()
			if err == storagemanager.ErrMaxFileSizeExceeded {
				log.Warn().Err(err).Any("payload", req).Msg("service::UpdateCommercialProfile - image size exceeds the maximum allowed limit")
				errCustom := errmsg.NewHttpErrors(400).Add("image", "image size exceeds the maximum allowed limit: 250KB.")
				return errCustom
			}
			log.Error().Err(err).Any("payload", req).Msg("service::UpdateCommercialProfile - failed to upload image to DOSpace")
			return err
		}

		req.ImgName = filename
		req.ImgUrl = fileurl

		// delete the current image
		if currProfile.ImgFIlename != nil {
			req.RemoveImage()
			err = storagemanager.DeleteFileFromDOSpace(ctx, *currProfile.ImgFIlename)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("service::UpdateCommercialProfile - failed to delete image from DOSpace")
				return err
			}
		}
	}

	return s.repo.UpdateCommercialProfile(ctx, req)
}

func (s *commercialService) CreateListing(ctx context.Context, req *entity.CreateListingReq) (any, error) {
	var (
		wg        sync.WaitGroup
		errCustom = errmsg.NewHttpErrors(400)
	)
	wg.Add(4)

	go func() {
		defer wg.Done()
		isTitleSafe, errTitle := s.safeGuard.IsTextSafe(ctx, req.Title)
		if errTitle != nil {
			errCustom.Add("title", errTitle.Error())
		}
		if !isTitleSafe {
			errCustom.Add("title", "title is not safe.")
		}

	}()
	go func() {
		defer wg.Done()
		isDescSafe, errDesc := s.safeGuard.IsTextSafe(ctx, req.Description)
		if errDesc != nil {
			errCustom.Add("description", errDesc.Error())
		}

		if !isDescSafe {
			errCustom.Add("description", "description is not safe.")
		}
	}()
	go func() {
		defer wg.Done()
		isImgSafe, errImg := s.safeGuard.IsImageSafe(ctx, &req.Img)
		if errImg != nil {
			errCustom.Add("image", errImg.Error())
		}
		if !isImgSafe {
			errCustom.Add("image", "image is not safe.")
		}
	}()
	go func() {
		defer wg.Done()
		errDuration := s.repo.IsDurationExist(ctx, req.Duration)
		if errDuration != nil {
			errCustom.Add("duration", "duration is not exist.")
		}
	}()
	wg.Wait()

	if errCustom.HasErrors() {
		req.RemoveImage()
		log.Warn().Err(errCustom).Any("payload", req).Msg("service::CreateCommercialListing - invalid payload")
		return nil, errCustom
	}

	// upload to digitalocean
	filename, fileurl, err := storagemanager.UploadBase64ToDOSpace(ctx, "commercials/listings", req.Img, 250)
	if err != nil {
		if err == storagemanager.ErrMaxFileSizeExceeded {
			req.RemoveImage()
			log.Warn().Err(err).Any("payload", req).Msg("service::CreateCommercialListing - image size exceeds the maximum allowed limit")
			errCustom := errmsg.NewHttpErrors(400).Add("image", "image size exceeds the maximum allowed limit: 250KB.")
			return nil, errCustom
		}
		log.Error().Err(err).Any("payload", req).Msg("service::CreateCommercialListing - failed to upload image to DOSpace")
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
		var resp entity.BuyCommercialPlanRes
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

func (s *commercialService) CreateCommercialService(ctx context.Context, req *entity.CreateCommServiceReq) error {
	return s.repo.CreateCommercialService(ctx, req)
}

func (s *commercialService) UpdateCommercialService(ctx context.Context, req *entity.UpdateCommercialServiceReq) error {
	return s.repo.UpdateCommercialService(ctx, req)
}

func (s *commercialService) GetCommercialListings(ctx context.Context, req *entity.GetListingsReq) (entity.GetListingsResp, error) {
	return s.repo.GetCommercialListings(ctx, req)
}

func (s *commercialService) GetCommercialListing(ctx context.Context, req *entity.GetCommercialListingReq) (entity.GetCommercialListingRes, error) {
	return s.repo.GetCommercialListing(ctx, req)
}

func (s *commercialService) GetListingHistories(ctx context.Context, req *entity.GetListingHistoriesReq) (entity.GetListingHistoriesRes, error) {
	return s.repo.GetListingHistories(ctx, req)
}

func (s *commercialService) GetListingInterests(ctx context.Context, req *entity.GetListingInterestReq) (entity.GetListingInterestRes, error) {
	return s.repo.GetListingInterests(ctx, req)
}

func (s *commercialService) GetInterestedListings(ctx context.Context, req *entity.GetInterestedListingsReq) (entity.GetInterestedListingsRes, error) {
	return s.repo.GetInterestedListings(ctx, req)
}

func (s *commercialService) ToggleListingInterest(ctx context.Context, req *entity.ToggleListingInterestReq) (string, error) {
	return s.repo.ToggleListingInterest(ctx, req)
}

func (s *commercialService) DeleteCommercialListing(ctx context.Context, req *entity.DeleteCommListingReq) error {
	return s.repo.DeleteCommercialListing(ctx, req)
}

func (s *commercialService) UpdateListing(ctx context.Context, req *entity.UpdateListingReq) error {
	var (
		wg          sync.WaitGroup
		errCustom   = errmsg.NewHttpErrors(400)
		currListing entity.GetCommercialListingRes
	)
	if req.Image != "" {
		wg.Add(3)
	} else {
		wg.Add(2)
	}

	go func() {
		defer wg.Done()
		isTitleSafe, errTitle := s.safeGuard.IsTextSafe(ctx, req.Title)
		if errTitle != nil {
			errCustom.Add("title", errTitle.Error())
		}
		if !isTitleSafe {
			errCustom.Add("title", "title is not safe.")
		}

	}()
	go func() {
		defer wg.Done()
		isDescSafe, errDesc := s.safeGuard.IsTextSafe(ctx, req.Desc)
		if errDesc != nil {
			errCustom.Add("description", errDesc.Error())
		}

		if !isDescSafe {
			errCustom.Add("description", "description is not safe.")
		}
	}()
	if req.Image != "" {
		go func() {
			defer wg.Done()
			isImgSafe, errImg := s.safeGuard.IsImageSafe(ctx, &req.Img)
			if errImg != nil {
				errCustom.Add("image", errImg.Error())
			}
			if !isImgSafe {
				errCustom.Add("image", "image is not safe.")
			}
		}()
	}

	wg.Wait()

	if errCustom.HasErrors() {
		req.RemoveImage()
		log.Warn().Err(errCustom).Any("payload", req).Msg("service::UpdateCommercialListing - invalid payload")
		return errCustom
	}

	if req.Image != "" {
		var err error

		// get the current listing
		currListing, err = s.repo.GetCommercialListing(ctx, &entity.GetCommercialListingReq{Id: req.Id, UserId: req.UserId})
		if err != nil {
			return err
		}

		// upload to digitalocena
		filename, fileurl, err := storagemanager.UploadBase64ToDOSpace(ctx, "commercials/listings", req.Image, 250)
		if err != nil {
			req.RemoveImage()
			if err == storagemanager.ErrMaxFileSizeExceeded {
				log.Warn().Err(err).Any("payload", req).Msg("service::UpdateCommercialListing - image size exceeds the maximum allowed limit")
				errCustom := errmsg.NewHttpErrors(400).Add("image", "image size exceeds the maximum allowed limit: 250KB.")
				return errCustom
			}
			log.Error().Err(err).Any("payload", req).Msg("service::UpdateCommercialListing - failed to upload image to DOSpace")
			return err
		}

		req.Img = fileurl
		req.ImgFilename = filename
	}

	err := s.repo.UpdateListing(ctx, req)
	if err != nil {
		return err
	}

	if req.Image != "" {
		// delete the current image
		if currListing.ImgFilename != nil {
			req.RemoveImage()
			err = storagemanager.DeleteFileFromDOSpace(ctx, *currListing.ImgFilename)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("service::UpdateCommercialListing - failed to delete image from DOSpace")
			}
		}
	}

	return nil
}

func (s *commercialService) GetCommercials(ctx context.Context, req *entity.GetCommercialsReq) (entity.GetCommercialsRes, error) {
	return s.repo.GetCommercials(ctx, req)
}

func (s *commercialService) GetCommercial(ctx context.Context, req *entity.GetCommercialReq) (entity.GetCommercialRes, error) {
	return s.repo.GetCommercial(ctx, req)
}

func (s *commercialService) BuyCommercialPlan(ctx context.Context, req *entity.BuyCommercialPlanReq) (entity.BuyCommercialPlanRes, error) {
	var resp entity.BuyCommercialPlanRes
	result, err := s.repo.BuyCommercialPlan(ctx, req)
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

func (s *commercialService) StripeWebhook(ctx context.Context, body []byte) error {
	var event stripe.Event

	err := json.Unmarshal(body, &event)
	if err != nil {
		log.Error().Err(err).Msg("service::StripeWebhook - failed to unmarshal body")
		return err
	}

	switch event.Type {
	case "checkout.session.completed":
		var (
			session  stripe.CheckoutSession
			duration int
		)
		err := json.Unmarshal(event.Data.Raw, &session)
		if err != nil {
			log.Error().Err(err).Msg("service::StripeWebhook - failed to unmarshal session")
			return err
		}

		if session.Metadata["listing_id"] != "" {
			duration, err = strconv.Atoi(session.Metadata["duration"])
			if err != nil {
				log.Error().Err(err).Any("metadata", session.Metadata).Msg("service::StripeWebhook - failed to convert duration to int")
				return err
			}
		}

		data := &entity.StripeWebhookData{
			PaymentId: session.Metadata["payment_id"],
			ListingId: session.Metadata["listing_id"],
			Duration:  duration,
			Status:    string(session.Status),
			Email:     session.CustomerEmail,
		}

		// handle payment
		err = s.repo.HandleCommercialPayment(ctx, data)
		if err != nil {
			return err
		}
	case "checkout.session.expired":
		var session stripe.CheckoutSession
		err := json.Unmarshal(event.Data.Raw, &session)
		if err != nil {
			log.Error().Err(err).Msg("service::StripeWebhook - failed to unmarshal session")
			return err
		}

		data := &entity.StripeWebhookData{
			PaymentId: session.Metadata["payment_id"],
			Status:    string(session.Status),
			Email:     session.CustomerEmail,
		}

		// handle payment
		err = s.repo.HandleCommercialPayment(ctx, data)
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *commercialService) AcceptListing(ctx context.Context, req *entity.AcceptListingReq) error {
	return s.repo.AcceptListing(ctx, req)
}
