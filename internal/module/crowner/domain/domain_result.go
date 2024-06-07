package domain

import "time"

type ListPubEventResult struct {
	Id               string    `db:"id"`
	CommunityId      *string   `db:"community_id"`
	CommunityName    *string   `db:"community_name"`
	Title            string    `db:"title"`
	City             string    `db:"city"`
	Province         string    `db:"province"`
	AcceptanceStatus string    `db:"acceptance_status"`
	IsVisible        bool      `db:"is_visible"`
	Datetime         time.Time `db:"date_time"`
	Price            float64   `db:"price"`
	ImageUrl         *string   `db:"image_url"`
	CreatedAt        time.Time `db:"created_at"`
	UpdatedAt        time.Time `db:"updated_at"`
}

type CreatePubEventResult struct {
	Crowner Crowner
	Detail  CrownerEventListing
}

type DetailEventResult struct {
	Id               string    `db:"id"`
	Title            string    `db:"title"`
	CityId           string    `db:"city_id"`
	ProvinceId       string    `db:"province_id"`
	CommunityId      *string   `db:"community_id"` // nullable
	UserId           string    `db:"user_id"`
	City             string    `db:"city"`
	Province         string    `db:"province"`
	CommunityName    *string   `db:"community_name"` // nullable
	Fname            string    `db:"first_name"`
	Lname            string    `db:"last_name"`
	Address          string    `db:"address"`
	Latitude         float64   `db:"latitude"`
	Longitude        float64   `db:"longitude"`
	About            string    `db:"about"`
	AcceptanceStatus int       `db:"acceptance_status"`
	IsVisible        bool      `db:"is_visible"`
	ImgURL           *string   `db:"image_url"`
	ImgFilename      *string   `db:"image_filename"`
	CreatedAt        time.Time `db:"created_at"`
	UpdatedAt        time.Time `db:"updated_at"`
	DateTime         time.Time `db:"date_time"`
	TimezoneId       string    `db:"timezone_id"`
	TzId             string    `db:"tz_identifier"`
	GmtOffset        string    `db:"gmt_offset"`
	RsvpCounter      int       `db:"rsvp_counter"`
	InterestCounter  int       `db:"interest_counter"`
	Price            float64   `db:"price"`
	Tags             []DetailEventTag
}

type DetailEventTag struct {
	Id    string `db:"id"`
	Title string `db:"title"`
}

type UploadFileResult struct {
	Filename string `json:"filename"`
	Url      string `json:"url"`
}

type EventInterestResult struct {
	Data []EventInterestResultList

	Page      int
	Paginate  int
	TotalData int
	TotalPage int
}

func (e *EventInterestResult) CountTotalPage() {
	if e.Paginate == 0 {
		e.Paginate = 1
	}

	totalPage := e.TotalData / e.Paginate
	if e.TotalData%e.Paginate != 0 {
		totalPage++
	}

	e.TotalPage = totalPage
}

type EventInterestResultList struct {
	UserId string `db:"user_id"`
	Email  string `db:"email"`
	Fname  string `db:"first_name"`
	Lname  string `db:"last_name"`
}

type EventRsvpResult struct {
	Data []EventRsvpResultList

	Page      int
	Paginate  int
	TotalData int
	TotalPage int
}

func (e *EventRsvpResult) CountTotalPage() {
	if e.Paginate == 0 {
		e.Paginate = 1
	}

	totalPage := e.TotalData / e.Paginate
	if e.TotalData%e.Paginate != 0 {
		totalPage++
	}

	e.TotalPage = totalPage
}

type EventRsvpResultList struct {
	UserId string `db:"user_id"`
	Email  string `db:"email"`
	Fname  string `db:"first_name"`
	Lname  string `db:"last_name"`
}
