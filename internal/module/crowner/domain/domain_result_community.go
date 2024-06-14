package domain

import "time"

type DetailCommunityResult struct {
	Id              string    `db:"id"`
	UserId          string    `db:"user_id"`
	CityId          string    `db:"city_id"`
	ProvinceId      string    `db:"province_id"`
	Title           string    `db:"title"`
	City            string    `db:"city"`
	Province        string    `db:"province"`
	Address         string    `db:"address"`
	Lat             float64   `db:"latitude"`
	Long            float64   `db:"longitude"`
	About           string    `db:"about"`
	AcceptanceStat  int64     `db:"acceptance_status"`
	IsVisible       bool      `db:"is_visible"`
	ImgUrl          *string   `db:"image_url"`
	ImgFilename     *string   `db:"image_filename"`
	CreatedAt       time.Time `db:"created_at"`
	UpdatedAt       time.Time `db:"updated_at"`
	FollowerCounter int64     `db:"follower_counter"`
	Tags            []DetailCommunityTag
}

type DetailCommunityTag struct {
	Id    string `db:"id"`
	Title string `db:"title"`
}

type CommunitiesResult struct {
	Data []CommunityResultList

	Page      int
	Paginate  int
	TotalData int
	TotalPage int
}

// CountTotalPage is a method to count the total page of the data.
// It will divide the total data with the paginate (limit data per page) value.
// this function must be called after the TotalData value is set.
func (e *CommunitiesResult) CountTotalPage() {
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

type CommunityResultList struct {
	Id             string    `db:"id"`
	CityId         string    `db:"city_id"`
	ProvinceId     string    `db:"province_id"`
	Title          string    `db:"title"`
	City           string    `db:"city"`
	Province       string    `db:"province"`
	AcceptanceStat int64     `db:"acceptance_status"`
	IsVisible      bool      `db:"is_visible"`
	ImgUrl         *string   `db:"image_url"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}

type CommunityFollowersResult struct {
	Data []CommunityFollowerResult

	Page      int
	Paginate  int
	TotalData int
	TotalPage int
}

// CountTotalPage is a method to count the total page of the data.
// It will divide the total data with the paginate (limit data per page) value.
// this function must be called after the TotalData value is set.
func (e *CommunityFollowersResult) CountTotalPage() {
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

type CommunityFollowerResult struct {
	UserId string  `db:"user_id"`
	Fname  string  `db:"fname"`
	Lname  string  `db:"lname"`
	Email  string  `db:"email"`
	ImgUrl *string `db:"image_url"`
}
