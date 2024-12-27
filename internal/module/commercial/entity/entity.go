package entity

import (
	"codebase-app/internal/module/user/domain"
	"codebase-app/pkg/errmsg"
	"codebase-app/pkg/types"
	"time"
)

type RegisterCommercialReq struct {
	Fname       string `json:"first_name" validate:"required"`
	Lname       string `json:"last_name" validate:"required"`
	Email       string `json:"email" validate:"required,email"`
	Pass        string `json:"password" validate:"required,strong_password"`
	PassConfirm string `json:"password_confirmation" validate:"required,eqfield=Pass"`

	CommercialName string `json:"commercial_name" validate:"required"`
	ServingCityId  string `json:"serving_city_id" validate:"ulid,exist=cities.id"`
	ServiceId      string `json:"service_id" validate:"omitempty,ulid,exist=commercial_services.id"`
	ServiceOther   string `json:"service_other"`
}

func (r *RegisterCommercialReq) Validate() error {
	errs := errmsg.NewHttpErrors(400)
	if r.ServiceOther != "" && r.ServiceId != "" {
		errs.Add("service_other", "service_other and service_id cannot be filled at the same time.")
	}

	if r.ServiceOther == "" && r.ServiceId == "" {
		errs.Add("service_id", "service_id or service_other is required.")
	}

	if errs.HasErrors() {
		return errs
	}

	return nil
}

type RegisterCommercialResult struct {
	domain.EmailVerificationToken
	Email string
}

type GetCommercialServicesReq struct {
	IsAccepted bool `json:"is_accepted"`
}

// {
//     "name": "{{$randomJobType}}",
//     "is_accepted": true
// }

type UpdateCommercialServiceReq struct {
	Id         string `validate:"ulid"`
	Name       string `json:"name" validate:"required"`
	IsAccepted bool   `json:"is_accepted"`
}

type CommercialService struct {
	Id         string `json:"id" db:"id"`
	Name       string `json:"name" db:"name"`
	IsAccepted bool   `json:"is_accepted" db:"is_accepted"`
}

type GetListingsReq struct {
	UserId string
	Role   string

	Page             int    `query:"page" validate:"required"`
	Paginate         int    `query:"paginate" validate:"required"`
	SortBy           string `query:"sort_by" validate:"oneof=created_at title"`
	SortType         string `query:"sort_type" validate:"oneof=asc desc"`
	AcceptanceStatus string `query:"acceptance_status" validate:"omitempty,oneof=idle accepted rejected"`
	IsPublished      string `query:"is_published" validate:"omitempty,oneof=true false"`
	Title            string `query:"title" validate:"omitempty,min=3"`
	CommercialName   string `query:"commercial_name" validate:"omitempty,min=3"`
	IsNeedAction     string `query:"is_need_action" validate:"omitempty,oneof=true false"`
}

func (r *GetListingsReq) SetDefault() {
	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 10
	}

	if r.SortBy == "" {
		r.SortBy = "created_at"
	}

	if r.SortType == "" {
		r.SortType = "desc"
	}
}

type GetListingsResp struct {
	Items []ListingItem `json:"items"`
	Meta  types.Meta    `json:"meta"`
}

type ListingItem struct {
	Id               string  `json:"id" db:"id"`
	CommercialName   *string `json:"commercial_name,omitempty" db:"commercial_name"`
	Title            string  `json:"title" db:"title"`
	City             string  `json:"city" db:"city"`
	Province         string  `json:"province" db:"province"`
	AcceptanceStatus string  `json:"acceptance_status" db:"acceptance_status"`
	IsPublished      bool    `json:"is_published" db:"is_published"`
	ImageURL         string  `json:"image_url" db:"image_url"`
	CreatedAt        string  `json:"created_at" db:"created_at"`
	EndDate          *string `json:"end_date" db:"end_date"`
}

type GetCommercialListingReq struct {
	UserId string
	Role   string

	Id string `json:"id" validate:"required,ulid"`
}

type GetCommercialListingRes struct {
	Id               string  `json:"id" db:"id"`
	CommercialId     *string `json:"commercial_id,omitempty" db:"commercial_id"`
	ServiceId        string  `json:"service_id" db:"service_id"`
	CityId           string  `json:"city_id" db:"city_id"`
	ProvinceId       string  `json:"province_id" db:"province_id"`
	City             string  `json:"city" db:"city"`
	Province         string  `json:"province" db:"province"`
	CommercialName   *string `json:"commercial_name,omitempty" db:"commercial_name"`
	Title            string  `json:"title" db:"title"`
	Desc             string  `json:"description" db:"description"`
	ImgUrl           string  `json:"image_url" db:"image_url"`
	AcceptanceStatus string  `json:"acceptance_status" db:"acceptance_status"`
	Latitude         float64 `json:"latitude" db:"latitude"`
	Longitude        float64 `json:"longitude" db:"longitude"`
	IsPublished      bool    `json:"is_published" db:"is_published"`
	InterestCounter  int64   `json:"interest_counter" db:"interest_counter"`

	Duration  *int64     `json:"duration" db:"duration"`
	StartDate *time.Time `json:"start_date" db:"start_date"`
	EndDate   *time.Time `json:"end_date" db:"end_date"`

	ServiceName string `json:"service_name" db:"service_name"`
	IsAccepted  bool   `json:"is_accepted" db:"is_accepted"`

	ImgFilename *string `json:"-" db:"image_filename"`
}

type ToggleCommListingPublishmentReq struct {
	UserId string

	Id string `json:"id" validate:"required,ulid"`
}

type ToggleCommListingPublishmentRes struct {
	Message string
}

type DeleteCommListingReq struct {
	UserId string

	Id string `json:"id" validate:"required,ulid"`
}

type CommercialPlan struct {
	Id       string  `json:"id" db:"id"`
	Name     string  `json:"name" db:"name"`
	Price    float64 `json:"price" db:"price"`
	Credits  int64   `json:"credits" db:"credits"`
	IsStatic bool    `json:"is_static" db:"is_static"`
}

type CommercialPlanDuration struct {
	Id       string  `json:"id" db:"id"`
	Name     string  `json:"name" db:"name"`
	Price    float64 `json:"price" db:"price"`
	Credits  int64   `json:"credits" db:"credits"`
	Duration int64   `json:"duration" db:"duration"`
}
