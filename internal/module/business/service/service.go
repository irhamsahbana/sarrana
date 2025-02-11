package service

import (
	integMixBread "codebase-app/internal/integration/mixbread"
	integSafeGuard "codebase-app/internal/integration/service-safe-guard"
	integStripe "codebase-app/internal/integration/stripe"
	stripeEnt "codebase-app/internal/integration/stripe/entity"
	"codebase-app/internal/module/business/entity"
	"codebase-app/internal/module/business/ports"

	// "encoding/json"

	"context"

	"github.com/shopspring/decimal"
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

func (s *businessService) BuyPlan(ctx context.Context, req *entity.BuyPlanReq) (entity.BuyPlanResp, error) {
	var resp entity.BuyPlanResp
	result, err := s.repo.BuyPlan(ctx, req)
	if err != nil {
		return resp, err
	}

	// add plan to stripe checkout session
	items := []stripeEnt.Item{
		{
			Productname:        result.Name,
			Qty:                req.Qty,
			ProductPriceInCent: result.Price.Mul(decimal.NewFromInt(100)).IntPart(),
		},
	}

	// add tax if exist
	if result.Tax != nil {
		items = append(items, stripeEnt.Item{
			Productname:        result.Tax.Name,
			Qty:                result.Tax.Qty,
			ProductPriceInCent: result.Tax.Total.Mul(decimal.NewFromInt(100)).IntPart(),
		})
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
