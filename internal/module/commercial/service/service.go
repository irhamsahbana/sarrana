package service

import (
	integration "codebase-app/internal/integration/stripe"
	stripeEnt "codebase-app/internal/integration/stripe/entity"
	"codebase-app/internal/module/commercial/entity"
	"codebase-app/internal/module/commercial/ports"
	"codebase-app/pkg/errmsg"
	storagemanager "codebase-app/pkg/storage-manager"
	"encoding/json"
	"strconv"

	"context"

	"github.com/rs/zerolog/log"
	"github.com/stripe/stripe-go/v81"
)

var _ ports.CommercialService = &commercialService{}

type commercialService struct {
	repo      ports.CommercialRepository
	stripeInt integration.StripeIntegrationContract
}

func NewCommercialService(
	repo ports.CommercialRepository,
	s integration.StripeIntegrationContract,
) *commercialService {
	return &commercialService{
		repo:      repo,
		stripeInt: s,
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

func (s *commercialService) CreateCommercialListing(ctx context.Context, req *entity.CreateCommListingReq) error {
	// upload to digitalocean
	filename, fileurl, err := storagemanager.UploadBase64ToDOSpace(ctx, "commercials/listings", req.Img, 250)
	if err != nil {
		if err == storagemanager.ErrMaxFileSizeExceeded {
			req.RemoveImage()
			log.Warn().Err(err).Any("payload", req).Msg("service::CreateCommercialListing - image size exceeds the maximum allowed limit")
			errCustom := errmsg.NewHttpErrors(400).Add("image", "image size exceeds the maximum allowed limit: 250KB.")
			return errCustom
		}
		log.Error().Err(err).Any("payload", req).Msg("service::CreateCommercialListing - failed to upload image to DOSpace")
		return err
	}

	req.ImgURL = fileurl
	req.ImgFilename = filename

	return s.repo.CreateCommercialListing(ctx, req)
}

func (s *commercialService) CreateCommercialService(ctx context.Context, req *entity.CreateCommServiceReq) error {
	return s.repo.CreateCommercialService(ctx, req)
}

func (s *commercialService) UpdateCommercialService(ctx context.Context, req *entity.UpdateCommercialServiceReq) error {
	return s.repo.UpdateCommercialService(ctx, req)
}

func (s *commercialService) GetCommercialListings(ctx context.Context, req *entity.GetCommercialListingsReq) (entity.GetCommercialListingsRes, error) {
	return s.repo.GetCommercialListings(ctx, req)
}

func (s *commercialService) GetCommercialListing(ctx context.Context, req *entity.GetCommercialListingReq) (entity.GetCommercialListingRes, error) {
	return s.repo.GetCommercialListing(ctx, req)
}

func (s *commercialService) GetListingHistories(ctx context.Context, req *entity.GetListingHistoriesReq) (entity.GetListingHistoriesRes, error) {
	return s.repo.GetListingHistories(ctx, req)
}

func (s *commercialService) TogglePublishCommListing(ctx context.Context, req *entity.ToggleCommListingPublishmentReq) (entity.ToggleCommListingPublishmentRes, error) {
	return s.repo.TogglePublishCommListing(ctx, req)
}

func (s *commercialService) ToggleListingInterest(ctx context.Context, req *entity.ToggleListingInterestReq) (string, error) {
	return s.repo.ToggleListingInterest(ctx, req)
}

func (s *commercialService) PublishCommercialListing(ctx context.Context, req *entity.PublishCommListingReq) error {
	return s.repo.PublishCommercialListing(ctx, req)
}

func (s *commercialService) PublishCommercialListingDirectly(ctx context.Context, req *entity.PublishCommListingReq) (entity.BuyCommercialPlanRes, error) {
	var resp entity.BuyCommercialPlanRes
	result, err := s.repo.PublishCommercialListingDirectly(ctx, req)
	if err != nil {
		return resp, err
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
		"duration":   strconv.Itoa(result.Duration),
	}

	session, err := s.stripeInt.CreateCheckoutSession(ctx, result.UserEmail, items, metadata)
	if err != nil {
		return resp, err
	}

	resp.Url = session.URL

	return resp, nil
}

func (s *commercialService) DeleteCommercialListing(ctx context.Context, req *entity.DeleteCommListingReq) error {
	return s.repo.DeleteCommercialListing(ctx, req)
}

func (s *commercialService) UpdateCommercialListing(ctx context.Context, req *entity.UpdateCommListingReq) error {
	if req.Image != "" {
		// get the current listing
		currListing, err := s.repo.GetCommercialListing(ctx, &entity.GetCommercialListingReq{Id: req.Id, UserId: req.UserId})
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

		// delete the current image
		if currListing.ImgFilename != nil {
			req.RemoveImage()
			err = storagemanager.DeleteFileFromDOSpace(ctx, *currListing.ImgFilename)
			if err != nil {
				log.Error().Err(err).Any("payload", req).Msg("service::UpdateCommercialListing - failed to delete image from DOSpace")
				return err
			}
		}
	}

	return s.repo.UpdateCommercialListing(ctx, req)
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

func (s *commercialService) GetPaymentDetail(ctx context.Context, req *entity.GetPaymentDetailReq) (entity.GetPaymentDetailResp, error) {
	var resp entity.GetPaymentDetailResp

	sess, err := s.stripeInt.CheckoutSessionDetail(ctx, req.SessionId)
	if err != nil {
		if stripeErr, ok := err.(*stripe.Error); ok {
			log.Error().Err(err).Msg("service::GetPaymentDetail - failed to get checkout session")
			return resp, errmsg.NewHttpErrors(stripeErr.HTTPStatusCode).Message(stripeErr.Msg)
		}

		return resp, err
	}

	resp.Status = string(sess.PaymentStatus)
	return resp, nil
}
