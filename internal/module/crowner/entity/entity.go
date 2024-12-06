package entity

type Crowner struct {
	Id       string  `json:"id" db:"id"`
	Title    string  `json:"title" db:"title"`
	Slug     string  `json:"slug" db:"slug"`
	City     string  `json:"city" db:"city"`
	Province string  `json:"province" db:"province"`
	ImgUrl   *string `json:"image_url" db:"image_url"`
}

type Commercial struct {
	Id       string  `json:"id" db:"id"`
	Title    string  `json:"title" db:"title"`
	Slug     string  `json:"slug" db:"slug"`
	City     string  `json:"city" db:"city"`
	Province string  `json:"province" db:"province"`
	ImgUrl   *string `json:"image_url" db:"image_url"`

	CommercialName string `json:"commercial_name" db:"commercial_name"`
	ServiceName    string `json:"service_name" db:"service_name"`
}

type CrownerEvent struct {
	Crowner
	DateTime  string `json:"date_time" db:"date_time"`
	TzId      string `json:"timezone_identifier" db:"timezone_identifier"`
	GmtOffset string `json:"gmt_offset" db:"gmt_offset"`
}

type GetLandingResponse struct {
	Events          []CrownerEvent `json:"events"`
	Communities     []Crowner      `json:"communities"`
	CommunityTutors []Crowner      `json:"community_tutors"`
	Commercials     []Commercial   `json:"commercials"`
}
