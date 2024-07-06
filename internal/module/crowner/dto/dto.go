package dto

type Meta struct {
	Page      int `db:"page" json:"page"`
	Paginate  int `db:"paginate" json:"paginate"`
	TotalData int `db:"total_data" json:"total_data"`
	TotalPage int `db:"total_page" json:"total_page"`
}

func (m *Meta) CountTotalPage() {
	if m.TotalData == 0 {
		m.TotalPage = 1
		return
	}

	if m.TotalData%m.Paginate == 0 {
		m.TotalPage = m.TotalData / m.Paginate
		return
	}

	m.TotalPage = (m.TotalData / m.Paginate) + 1

	if m.TotalPage == 0 {
		m.TotalPage = 1
	}
}

type DeleteEventRequest struct {
	UserId string
	Role   string

	EventId string `params:"id" validate:"required,ulid,exist=crowners.id"`
}

type UpdateVisibilityRequest struct {
	UserId string
	Role   string

	EventId    string `params:"id" validate:"required,ulid,exist=crowners.id"`
	Visibility bool   `json:"visibility"`
}

type UpdateAcceptanceStatusRequest struct {
	UserId string
	Role   string

	CrownerId           string `params:"id" validate:"required,ulid,exist=crowners.id"`
	AcceptanceStatus    string `json:"acceptance_status" validate:"required,oneof=idle accepted rejected"`
	AcceptanceStatusInt int64
}

func (r *UpdateAcceptanceStatusRequest) SetDefaults() {
	switch r.AcceptanceStatus {
	case "idle":
		r.AcceptanceStatusInt = 1
	case "accepted":
		r.AcceptanceStatusInt = 2
	case "rejected":
		r.AcceptanceStatusInt = 3
	}
}

type CrownerTag struct {
	Id    string `json:"id"`
	Title string `json:"title"`
}

type DashboardRequest struct {
	UserId string

	Events          int `query:"events" validate:"omitempty,max=10"`
	CommunityEvents int `query:"community_events" validate:"omitempty,max=10"`
	Communities     int `query:"communities" validate:"omitempty,max=10"`
	CommunityTutors int `query:"community_tutors" validate:"omitempty,max=10"`
}

type DashboardResponse struct {
	Events          []DashboardEvent          `json:"events"`
	Communities     []DashboardCommunity      `json:"communities"`
	CommunityEvents []DashboardEvent          `json:"community_events"`
	CommunityTutors []DashboardCommunityTutor `json:"community_tutors"`
}

type DashboardEvent struct {
	Id               string  `json:"id" db:"id"`
	ProvinceId       string  `json:"province_id" db:"province_id"`
	CityId           string  `json:"city_id" db:"city_id"`
	Title            string  `json:"title" db:"title"`
	City             string  `json:"city" db:"city"`
	Province         string  `json:"province" db:"province"`
	DateTime         string  `json:"date_time" db:"date_time"`
	GmtOffset        string  `json:"gmt_offset" db:"gmt_offset"`
	ImgUrl           *string `json:"image_url" db:"image_url"`
	Price            float64 `json:"price" db:"price"`
	PriceFormatted   string  `json:"price_formatted"`
	AcceptanceStatus string  `json:"acceptance_status" db:"acceptance_status"`
}

type DashboardCommunity struct {
	Id               string  `json:"id" db:"id"`
	ProvinceId       string  `json:"province_id" db:"province_id"`
	CityId           string  `json:"city_id" db:"city_id"`
	Title            string  `json:"title" db:"title"`
	City             string  `json:"city" db:"city"`
	Province         string  `json:"province" db:"province"`
	ImgUrl           *string `json:"image_url" db:"image_url"`
	AcceptanceStatus string  `json:"acceptance_status" db:"acceptance_status"`
}

type DashboardCommunityTutor struct {
	Id                  string  `json:"id" db:"id"`
	ProvinceId          string  `json:"province_id" db:"province_id"`
	CityId              string  `json:"city_id" db:"city_id"`
	Title               string  `json:"title" db:"title"`
	City                string  `json:"city" db:"city"`
	Province            string  `json:"province" db:"province"`
	ImgUrl              *string `json:"image_url" db:"image_url"`
	HourlyRate          float64 `json:"hourly_rate" db:"hourly_rate"`
	HourlyRateFormatted string  `json:"hourly_rate_formatted"`
	AcceptanceStatus    string  `json:"acceptance_status" db:"acceptance_status"`
}

type ListInterestRequest struct {
	UserId string

	ListingType string `query:"listing_type" validate:"omitempty,oneof=events communities community_tutors"`
	Sort        string `query:"sort" validate:"required,oneof=newest oldest"`

	Page     int `query:"page" validate:"required,min=1"`
	Paginate int `query:"paginate" validate:"required,min=1"`

	ListingTypeInt int
}

func (r *ListInterestRequest) SetDefaults() {
	if r.Sort == "" {
		r.Sort = "newest"
	}

	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 1
	}

	switch r.ListingType {
	case "events":
		r.ListingTypeInt = 1
	case "communities":
		r.ListingTypeInt = 2
	case "community_tutors":
		r.ListingTypeInt = 3
	}
}

type ListInterestResponse struct {
	Items []InterestItem `json:"items"`
	Meta  Meta           `json:"meta"`
}

type InterestItem struct {
	Id                   string  `json:"id" db:"id"`
	ProvinceId           string  `json:"province_id" db:"province_id"`
	CityId               string  `json:"city_id" db:"city_id"`
	ListingType          string  `json:"listing_type" db:"listing_type"`
	ListingTypeFormatted string  `json:"listing_type_formatted"`
	City                 string  `json:"city" db:"city"`
	Province             string  `json:"province" db:"province"`
	Title                string  `json:"title" db:"title"`
	ImgUrl               *string `json:"image_url" db:"image_url"`
}
