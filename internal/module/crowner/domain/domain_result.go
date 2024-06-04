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

type UploadFileResult struct {
	Filename string `json:"filename"`
	Url      string `json:"url"`
}
