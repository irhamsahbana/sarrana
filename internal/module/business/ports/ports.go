package ports

import (
	"codebase-app/internal/module/business/entity"
	"context"

	"github.com/shopspring/decimal"
)

type BusinessRepository interface {
	RegisterPersonal(ctx context.Context, req *entity.RegisterPersonalReq) (entity.RegisterResult, error)
	RegisterCompany(ctx context.Context, req *entity.RegisterCompanyReq) (entity.RegisterResult, error)
	UpdateRegistryFile(ctx context.Context, req *entity.UpdateRegistryFileReq) error

	GetServices(ctx context.Context, req *entity.GetServicesReq) ([]entity.Service, error)
	GetPlans(ctx context.Context) ([]entity.Plan, error)
	GetPlansDuration(ctx context.Context) ([]entity.PlanDuration, error)
	GetProfile(ctx context.Context, userId string) (entity.Profile, error)
	GetCredits(ctx context.Context, userId string) (*decimal.Decimal, error)
	UpdateProfile(ctx context.Context, req *entity.UpdateProfileReq) error

	CreateListingWithCredits(ctx context.Context, req *entity.CreateListingReq) (listingId string, err error)
	RepublishListingWithCredits(ctx context.Context, req *entity.RepublishListingReq) error
	IsCreditsSufficient(ctx context.Context, req *entity.CreateListingReq) error
	CreateListingDirectly(ctx context.Context, req *entity.CreateListingReq) (entity.DirectPublishResult, error)
	RepublishListingDirectly(ctx context.Context, req *entity.RepublishListingReq) (entity.DirectPublishResult, error)
	CreateListingAsDraft(ctx context.Context, req *entity.CreateListingReq) (entity.DirectPublishResult, error)
	UpdateListing(ctx context.Context, req *entity.UpdateListingReq) error

	DeleteListing(ctx context.Context, req *entity.DeleteListingReq) error
	GetListings(ctx context.Context, req *entity.GetListingsReq) (entity.GetListingsResp, error)
	GetListing(ctx context.Context, req *entity.GetListingReq) (entity.GetListingResp, error)
	GetListingHistories(ctx context.Context, req *entity.GetListingHistoriesReq) (entity.GetListingHistoriesResp, error)
	GetListingInterests(ctx context.Context, req *entity.GetListingInterestReq) (entity.GetListingInterestResp, error)
	CalculateListing(ctx context.Context, req *entity.CalculateListingReq) (entity.CalculateListingResp, error)

	GetInterestedListings(ctx context.Context, req *entity.GetInterestedListingsReq) (entity.GetInterestedListingsResp, error)
	CreateInterestToListing(ctx context.Context, req *entity.ToggleListingInterestReq) error
	DeleteInterestToListing(ctx context.Context, req *entity.ToggleListingInterestReq) error

	RateBusiness(ctx context.Context, req *entity.RateBusinessReq) error

	BuyPlan(ctx context.Context, req *entity.BuyPlanReq) (entity.BuyPlanResult, error)

	PublishEmailVerification(ctx context.Context, email, token string) error
	PublishListingModeration(ctx context.Context, listingId string) error

	IsDurationExist(ctx context.Context, duration int64) error
	IsBusinessCompany(ctx context.Context, userId string) (bool, error)
	IsBusinessVerified(ctx context.Context, userId string) (entity.VerificationStatus, error)

	GetListingRecommendations(ctx context.Context, req *entity.GetListingRecommendationsReq) (entity.GetListingRecommendationsResp, error)

	AnalyticRepository
}

type BusinessService interface {
	RegisterPersonal(ctx context.Context, req *entity.RegisterPersonalReq) error
	RegisterCompany(ctx context.Context, req *entity.RegisterCompanyReq) error
	UpdateRegistryFile(ctx context.Context, req *entity.UpdateRegistryFileReq) error

	GetServices(ctx context.Context, req *entity.GetServicesReq) ([]entity.Service, error)
	GetPlans(ctx context.Context) ([]entity.Plan, error)
	GetPlansDuration(ctx context.Context) ([]entity.PlanDuration, error)
	GetProfile(ctx context.Context, userId string) (entity.Profile, error)
	GetCredits(ctx context.Context, userId string) (*decimal.Decimal, error)
	GetVerificationStatus(ctx context.Context, userId string) (entity.VerificationStatus, error)
	UpdateProfile(ctx context.Context, req *entity.UpdateProfileReq) error

	CreateListing(ctx context.Context, req *entity.CreateListingReq) (any, error)
	UpdateListing(ctx context.Context, req *entity.UpdateListingReq) error
	DeleteListing(ctx context.Context, req *entity.DeleteListingReq) error
	RepublishListing(ctx context.Context, req *entity.RepublishListingReq) (any, error)
	GetListings(ctx context.Context, req *entity.GetListingsReq) (entity.GetListingsResp, error)
	GetListing(ctx context.Context, req *entity.GetListingReq) (entity.GetListingResp, error)
	GetListingHistories(ctx context.Context, req *entity.GetListingHistoriesReq) (entity.GetListingHistoriesResp, error)
	GetListingInterests(ctx context.Context, req *entity.GetListingInterestReq) (entity.GetListingInterestResp, error)
	CalculateListing(ctx context.Context, req *entity.CalculateListingReq) (entity.CalculateListingResp, error)

	GetInterestedListings(ctx context.Context, req *entity.GetInterestedListingsReq) (entity.GetInterestedListingsResp, error)
	CreateInterestToListing(ctx context.Context, req *entity.ToggleListingInterestReq) error
	DeleteInterestToListing(ctx context.Context, req *entity.ToggleListingInterestReq) error

	RateBusiness(ctx context.Context, req *entity.RateBusinessReq) error

	BuyPlan(ctx context.Context, req *entity.BuyPlanReq) (entity.BuyPlanResp, error)

	GetListingRecommendations(ctx context.Context, req *entity.GetListingRecommendationsReq) (entity.GetListingRecommendationsResp, error)

	AnalyticService
}

type BusinessPublicRepository interface {
	GetRegistry(ctx context.Context, req *entity.GetPublicRegistryReq) (entity.GetPublicRegistryResp, error)
	GetListings(ctx context.Context, req *entity.GetPublicListingsReq) (entity.GetPublicListingsResp, error)
	GetListing(ctx context.Context, req *entity.GetPublicListingReq) (entity.GetPublicListingResp, error)
	GetRelatedListings(ctx context.Context, req *entity.GetPublicRelatedListingsReq) (entity.GetPublicListingsResp, error)
	GetSimillarListings(ctx context.Context, req *entity.GetPublicSimillarListingsReq) (entity.GetPublicSimillarListingsResp, error)
}

type BusinessPublicService interface {
	GetRegistry(ctx context.Context, req *entity.GetPublicRegistryReq) (entity.GetPublicRegistryResp, error)
	GetListings(ctx context.Context, req *entity.GetPublicListingsReq) (entity.GetPublicListingsResp, error)
	GetListing(ctx context.Context, req *entity.GetPublicListingReq) (entity.GetPublicListingResp, error)
	GetRelatedListings(ctx context.Context, req *entity.GetPublicRelatedListingsReq) (entity.GetPublicListingsResp, error)
	GetSimillarListings(ctx context.Context, req *entity.GetPublicSimillarListingsReq) (entity.GetPublicSimillarListingsResp, error)
}

type AdminRepository interface {
	CreateService(ctx context.Context, req *entity.CreateServiceReq) error
	UpdateService(ctx context.Context, req *entity.UpdateServiceReq) error
	DeleteService(ctx context.Context, req *entity.DeleteServiceReq) error
	GetListings(ctx context.Context, req *entity.GetAdminListingsReq) (entity.GetAdminListingsResp, error)
	GetListing(ctx context.Context, req *entity.GetAdminListingReq) (entity.GetAdminListingResp, error)
	UpdateListingStatus(ctx context.Context, req *entity.UpdateListingStatusReq) error
	GetRegistries(ctx context.Context, req *entity.GetAdminRegistriesReq) (entity.GetAdminRegistriesResp, error)
	GetRegistry(ctx context.Context, req *entity.GetAdminRegistryReq) (entity.GetAdminRegistryResp, error)
	UpdateRegistryAccStatus(ctx context.Context, req *entity.UpdateRegistryAccStatusReq) error
	DeleteListing(ctx context.Context, req *entity.AdminDeleteListingReq) error
	DeleteRegistry(ctx context.Context, req *entity.AdminDeleteRegistryReq) error

	CreateDocsRequest(ctx context.Context, req *entity.CreateAdminRegistryDocsRequest) error
	UpdateListing(ctx context.Context, req *entity.UpdateListingReq) error
}

type AdminService interface {
	CreateService(ctx context.Context, req *entity.CreateServiceReq) error
	UpdateService(ctx context.Context, req *entity.UpdateServiceReq) error
	DeleteService(ctx context.Context, req *entity.DeleteServiceReq) error
	GetListings(ctx context.Context, req *entity.GetAdminListingsReq) (entity.GetAdminListingsResp, error)
	GetListing(ctx context.Context, req *entity.GetAdminListingReq) (entity.GetAdminListingResp, error)
	UpdateListingStatus(ctx context.Context, req *entity.UpdateListingStatusReq) error
	GetRegistries(ctx context.Context, req *entity.GetAdminRegistriesReq) (entity.GetAdminRegistriesResp, error)
	GetRegistry(ctx context.Context, req *entity.GetAdminRegistryReq) (entity.GetAdminRegistryResp, error)
	UpdateRegistryAccStatus(ctx context.Context, req *entity.UpdateRegistryAccStatusReq) error
	DeleteListing(ctx context.Context, req *entity.AdminDeleteListingReq) error
	DeleteRegistry(ctx context.Context, req *entity.AdminDeleteRegistryReq) error

	CreateDocsRequest(ctx context.Context, req *entity.CreateAdminRegistryDocsRequest) error
	UpdateListing(ctx context.Context, req *entity.UpdateListingReq) error
}
