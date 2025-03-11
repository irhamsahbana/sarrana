package service

import (
	integMixBread "codebase-app/internal/integration/mixbread"
	integSafeGuard "codebase-app/internal/integration/service-safe-guard"
	integStripe "codebase-app/internal/integration/stripe"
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

func (s *businessService) GetProfile(ctx context.Context, userId string) (entity.Profile, error) {
	return s.repo.GetProfile(ctx, userId)
}

func (s *businessService) GetCredits(ctx context.Context, userId string) (*decimal.Decimal, error) {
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

func (s *businessService) RateBusiness(ctx context.Context, req *entity.RateBusinessReq) error {
	return s.repo.RateBusiness(ctx, req)
}

func (s *businessService) CalculateListing(ctx context.Context, req *entity.CalculateListingReq) (entity.CalculateListingResp, error) {
	return s.repo.CalculateListing(ctx, req)
}

func (s *businessService) CreateInterestToListing(ctx context.Context, req *entity.ToggleListingInterestReq) error {
	return s.repo.CreateInterestToListing(ctx, req)
}

func (s *businessService) DeleteInterestToListing(ctx context.Context, req *entity.ToggleListingInterestReq) error {
	return s.repo.DeleteInterestToListing(ctx, req)
}

func (s *businessService) GetListingRecommendations(ctx context.Context, req *entity.GetListingRecommendationsReq) (entity.GetListingRecommendationsResp, error) {
	return s.repo.GetListingRecommendations(ctx, req)
}
