package domain

import "time"

type DetailCommunityTutorResult struct {
	Id             string    `db:"id"`
	UserId         string    `db:"user_id"`
	CityId         string    `db:"city_id"`
	ProvinceId     string    `db:"province_id"`
	Title          string    `db:"title"`
	City           string    `db:"city"`
	Province       string    `db:"province"`
	Address        string    `db:"address"`
	Lat            float64   `db:"latitude"`
	Long           float64   `db:"longitude"`
	About          string    `db:"about"`
	AcceptanceStat int64     `db:"acceptance_status"`
	IsVisible      bool      `db:"is_visible"`
	ImgUrl         *string   `db:"image_url"`
	ImgFilename    *string   `db:"image_filename"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
	HourlyRate     float64   `db:"hourly_rate"`
	InterestCount  int64     `db:"interest_counter"`
	Tags           []TagResult
}

type CommunityTutorsResult struct {
	Data []CommunityTutorResultList

	Page      int
	Paginate  int
	TotalData int
	TotalPage int
}

// CountTotalPage is a method to count the total page of the data.
// It will divide the total data with the paginate (limit data per page) value.
// this function must be called after the TotalData value is set.
func (e *CommunityTutorsResult) CountTotalPage() {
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

type CommunityTutorResultList struct {
	Id             string    `db:"id"`
	CityId         string    `db:"city_id"`
	ProvinceId     string    `db:"province_id"`
	Title          string    `db:"title"`
	City           string    `db:"city"`
	Province       string    `db:"province"`
	AcceptanceStat int64     `db:"acceptance_status"`
	IsVisible      bool      `db:"is_visible"`
	ImgUrl         *string   `db:"image_url"`
	HourlyRate     float64   `db:"hourly_rate"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}
