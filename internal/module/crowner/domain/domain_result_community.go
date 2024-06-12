package domain

import "time"

type DetailCommunityResult struct {
	ImgFilename *string `db:"img_filename"`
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
	AcceptanceStat string    `db:"acceptance_status"`
	IsVisible      bool      `db:"is_visible"`
	ImageUrl       *string   `db:"image_url"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}

type CommunityFollowersResult struct {
}
