package ports

import (
	"codebase-app/internal/module/commercial/entity"
	"context"
)

type CommercialRepository interface {
	RegisterCommercial(ctx context.Context, req *entity.RegisterCommercialReq) (entity.RegisterCommercialResult, error)
	GetCommercialServices(ctx context.Context, req *entity.GetCommercialServicesReq) ([]entity.CommercialService, error)
	GetCommercialPlans(ctx context.Context) ([]entity.CommercialPlan, error)
	GetCommercialPlansDuration(ctx context.Context) ([]entity.CommercialPlanDuration, error)
	GetCommercialProfile(ctx context.Context, userId string) (entity.CommercialProfile, error)
	GetCommercialCredits(ctx context.Context, userId string) (*int64, error)
	UpdateCommercialProfile(ctx context.Context, req *entity.UpdateCommProfileReq) error

	GetCommercials(ctx context.Context, req *entity.GetCommercialsReq) (entity.GetCommercialsRes, error)
	GetCommercial(ctx context.Context, req *entity.GetCommercialReq) (entity.GetCommercialRes, error)

	CreateCommercialService(ctx context.Context, req *entity.CreateCommServiceReq) error
	UpdateCommercialService(ctx context.Context, req *entity.UpdateCommercialServiceReq) error

	CreateCommercialListing(ctx context.Context, req *entity.CreateCommListingReq) error
	DeleteCommercialListing(ctx context.Context, req *entity.DeleteCommListingReq) error
	GetCommercialListings(ctx context.Context, req *entity.GetCommercialListingsReq) (entity.GetCommercialListingsRes, error)
	GetCommercialListing(ctx context.Context, req *entity.GetCommercialListingReq) (entity.GetCommercialListingRes, error)
	UpdateCommercialListing(ctx context.Context, req *entity.UpdateCommListingReq) error
	GetListingHistories(ctx context.Context, req *entity.GetListingHistoriesReq) (entity.GetListingHistoriesRes, error)
	GetListingInterests(ctx context.Context, req *entity.GetListingInterestReq) (entity.GetListingInterestRes, error)
	GetInterestedListings(ctx context.Context, req *entity.GetInterestedListingsReq) (entity.GetInterestedListingsRes, error)
	TogglePublishCommListing(ctx context.Context, req *entity.ToggleCommListingPublishmentReq) (entity.ToggleCommListingPublishmentRes, error)
	ToggleListingInterest(ctx context.Context, req *entity.ToggleListingInterestReq) (string, error)
	PublishCommercialListing(ctx context.Context, req *entity.PublishCommListingReq) error
	PublishCommercialListingDirectly(ctx context.Context, req *entity.PublishCommListingReq) (entity.DirectPublishResult, error)

	BuyCommercialPlan(ctx context.Context, req *entity.BuyCommercialPlanReq) (entity.BuyCommercialPlanResult, error)
	HandleCommercialPayment(ctx context.Context, req *entity.StripeWebhookData) error

	AcceptListing(ctx context.Context, req *entity.AcceptListingReq) error

	PublishEmailVerification(ctx context.Context, email, token string) error
}

type CommercialService interface {
	RegisterCommercial(ctx context.Context, req *entity.RegisterCommercialReq) error
	GetCommercialServices(ctx context.Context, req *entity.GetCommercialServicesReq) ([]entity.CommercialService, error)
	GetCommercialPlans(ctx context.Context) ([]entity.CommercialPlan, error)
	GetCommercialPlansDuration(ctx context.Context) ([]entity.CommercialPlanDuration, error)
	GetCommercialProfile(ctx context.Context, userId string) (entity.CommercialProfile, error)
	GetCommercialCredits(ctx context.Context, userId string) (*int64, error)
	UpdateCommercialProfile(ctx context.Context, req *entity.UpdateCommProfileReq) error

	GetCommercials(ctx context.Context, req *entity.GetCommercialsReq) (entity.GetCommercialsRes, error)
	GetCommercial(ctx context.Context, req *entity.GetCommercialReq) (entity.GetCommercialRes, error)

	CreateCommercialService(ctx context.Context, req *entity.CreateCommServiceReq) error
	UpdateCommercialService(ctx context.Context, req *entity.UpdateCommercialServiceReq) error

	UpdateCommercialListing(ctx context.Context, req *entity.UpdateCommListingReq) error
	CreateCommercialListing(ctx context.Context, req *entity.CreateCommListingReq) error
	DeleteCommercialListing(ctx context.Context, req *entity.DeleteCommListingReq) error
	GetCommercialListings(ctx context.Context, req *entity.GetCommercialListingsReq) (entity.GetCommercialListingsRes, error)
	GetCommercialListing(ctx context.Context, req *entity.GetCommercialListingReq) (entity.GetCommercialListingRes, error)
	GetListingHistories(ctx context.Context, req *entity.GetListingHistoriesReq) (entity.GetListingHistoriesRes, error)
	GetListingInterests(ctx context.Context, req *entity.GetListingInterestReq) (entity.GetListingInterestRes, error)
	GetInterestedListings(ctx context.Context, req *entity.GetInterestedListingsReq) (entity.GetInterestedListingsRes, error)
	TogglePublishCommListing(ctx context.Context, req *entity.ToggleCommListingPublishmentReq) (entity.ToggleCommListingPublishmentRes, error)
	ToggleListingInterest(ctx context.Context, req *entity.ToggleListingInterestReq) (string, error)
	PublishCommercialListing(ctx context.Context, req *entity.PublishCommListingReq) error
	PublishCommercialListingDirectly(ctx context.Context, req *entity.PublishCommListingReq) (entity.BuyCommercialPlanRes, error)

	BuyCommercialPlan(ctx context.Context, req *entity.BuyCommercialPlanReq) (entity.BuyCommercialPlanRes, error)

	AcceptListing(ctx context.Context, req *entity.AcceptListingReq) error

	StripeWebhook(ctx context.Context, body []byte) error
}

type CommercialPublicRepository interface {
	GetListings(ctx context.Context, req *entity.GetPublicListingsReq) (entity.GetPublicListingsRes, error)
	GetListing(ctx context.Context, req *entity.GetPublicListingReq) (entity.GetPublicListingRes, error)
	GetSearch(ctx context.Context, req *entity.GetPublicSearchReq) ([]entity.GetPublicSearchResp, error)
}

type CommercialPublicService interface {
	GetListings(ctx context.Context, req *entity.GetPublicListingsReq) (entity.GetPublicListingsRes, error)
	GetListing(ctx context.Context, req *entity.GetPublicListingReq) (entity.GetPublicListingRes, error)
	GetSearch(ctx context.Context, req *entity.GetPublicSearchReq) ([]entity.GetPublicSearchResp, error)
}
