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

	CreateListingWithCredits(ctx context.Context, req *entity.CreateListingReq) error
	CreateListingDirectly(ctx context.Context, req *entity.CreateListingReq) (entity.DirectPublishResult, error)

	DeleteCommercialListing(ctx context.Context, req *entity.DeleteCommListingReq) error
	GetCommercialListings(ctx context.Context, req *entity.GetCommercialListingsReq) (entity.GetCommercialListingsRes, error)
	GetCommercialListing(ctx context.Context, req *entity.GetCommercialListingReq) (entity.GetCommercialListingRes, error)
	UpdateCommercialListing(ctx context.Context, req *entity.UpdateCommListingReq) error
	GetListingHistories(ctx context.Context, req *entity.GetListingHistoriesReq) (entity.GetListingHistoriesRes, error)
	GetListingInterests(ctx context.Context, req *entity.GetListingInterestReq) (entity.GetListingInterestRes, error)
	GetInterestedListings(ctx context.Context, req *entity.GetInterestedListingsReq) (entity.GetInterestedListingsRes, error)
	ToggleListingInterest(ctx context.Context, req *entity.ToggleListingInterestReq) (string, error)

	BuyCommercialPlan(ctx context.Context, req *entity.BuyCommercialPlanReq) (entity.BuyCommercialPlanResult, error)
	HandleCommercialPayment(ctx context.Context, req *entity.StripeWebhookData) error

	AcceptListing(ctx context.Context, req *entity.AcceptListingReq) error

	PublishEmailVerification(ctx context.Context, email, token string) error

	IsDurationExist(ctx context.Context, duration int64) error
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
	CreateListing(ctx context.Context, req *entity.CreateListingReq) (any, error)
	DeleteCommercialListing(ctx context.Context, req *entity.DeleteCommListingReq) error
	GetCommercialListings(ctx context.Context, req *entity.GetCommercialListingsReq) (entity.GetCommercialListingsRes, error)
	GetCommercialListing(ctx context.Context, req *entity.GetCommercialListingReq) (entity.GetCommercialListingRes, error)
	GetListingHistories(ctx context.Context, req *entity.GetListingHistoriesReq) (entity.GetListingHistoriesRes, error)
	GetListingInterests(ctx context.Context, req *entity.GetListingInterestReq) (entity.GetListingInterestRes, error)
	GetInterestedListings(ctx context.Context, req *entity.GetInterestedListingsReq) (entity.GetInterestedListingsRes, error)
	ToggleListingInterest(ctx context.Context, req *entity.ToggleListingInterestReq) (string, error)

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
