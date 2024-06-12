package domain

import "time"

type PubEventsResult struct {
	Data []PubEventResultList

	Page      int
	Paginate  int
	TotalData int
	TotalPage int
}

// CountTotalPage is a method to count the total page of the data.
// It will divide the total data with the paginate (limit data per page) value.
// this function must be called after the TotalData value is set.
func (p *PubEventsResult) CountTotalPage() {
	if p.Paginate == 0 {
		p.Paginate = 1
	}

	totalPage := p.TotalData / p.Paginate
	if p.TotalData%p.Paginate != 0 {
		totalPage++
	}

	p.TotalPage = totalPage
	if p.TotalPage == 0 {
		p.TotalPage = 1
	}
}

type PubEventResultList struct {
	Id             string    `db:"id"`
	CityId         string    `db:"city_id"`
	ProvinceId     string    `db:"province_id"`
	TimezoneId     string    `db:"timezone_id"`
	CommunityId    *string   `db:"community_id"`
	City           string    `db:"city"`
	Province       string    `db:"province"`
	TzId           string    `db:"tz_identifier"`
	GmtOffset      string    `db:"gmt_offset"`
	CommunityName  *string   `db:"community_name"`
	Title          string    `db:"title"`
	AcceptanceStat int       `db:"acceptance_status"`
	IsVisible      bool      `db:"is_visible"`
	Datetime       time.Time `db:"date_time"`
	Price          float64   `db:"price"`
	ImgUrl         *string   `db:"image_url"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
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

// CountTotalPage is a method to count the total page of the data.
// It will divide the total data with the paginate (limit data per page) value.
// this function must be called after the TotalData value is set.
func (e *EventInterestResult) CountTotalPage() {
	if e.Paginate == 0 {
		e.Paginate = 1
	}

	totalPage := e.TotalData / e.Paginate
	if e.TotalData%e.Paginate != 0 {
		totalPage++
	}

	e.TotalPage = totalPage
	if e.TotalPage == 0 {
		e.TotalPage = 1
	}
}

type EventInterestResultList struct {
	UserId        string  `db:"user_id"`
	Email         string  `db:"email"`
	Fname         string  `db:"first_name"`
	Lname         string  `db:"last_name"`
	ProfilePicUrl *string `db:"profile_picture_url"`
}

type EventRsvpResult struct {
	Data []EventRsvpResultList

	Page      int
	Paginate  int
	TotalData int
	TotalPage int
}

// CountTotalPage is a method to count the total page of the data.
// It will divide the total data with the paginate (limit data per page) value.
// this function must be called after the TotalData value is set.
func (e *EventRsvpResult) CountTotalPage() {
	if e.Paginate == 0 {
		e.Paginate = 1
	}

	totalPage := e.TotalData / e.Paginate
	if e.TotalData%e.Paginate != 0 {
		totalPage++
	}

	e.TotalPage = totalPage
	if e.TotalPage == 0 {
		e.TotalPage = 1
	}
}

type EventRsvpResultList struct {
	UserId        string  `db:"user_id"`
	Email         string  `db:"email"`
	Fname         string  `db:"first_name"`
	Lname         string  `db:"last_name"`
	ProfilePicUrl *string `db:"profile_picture_url"`
}
