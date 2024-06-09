package dto

type DetailPubEventRequest struct {
	UserId string
	Role   string

	EventId string `params:"id" validate:"required,ulid"`

	WithSoftDeleted bool
}

type DetailPubEventResponse struct {
	Id             string  `json:"id"`
	Title          string  `json:"title"`
	CityId         string  `json:"city_id"`
	ProvinceId     string  `json:"province_id"`
	City           string  `json:"city"`
	Province       string  `json:"province"`
	Address        string  `json:"address"`
	Lat            float64 `json:"latitude"`
	Long           float64 `json:"longitude"`
	About          string  `json:"about"`
	AcceptanceStat string  `json:"acceptance_status"`
	IsVisible      bool    `json:"is_visible"`
	ImageUrl       *string `json:"image_url"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`

	TimezoneId  string `json:"timezone_id"`
	TzId        string `json:"tz_identifier"`
	GmtOffset   string `json:"gmt_offset"`
	Datetime    string `json:"date_time"`
	RsvpCounter int    `json:"rsvp_counter"`
	IntCounter  int    `json:"interest_counter"`
	Price       string `json:"price"`

	Tags []DetailPubEventTag `json:"tags"`
}

type DetailPubEventTag struct {
	Id    string `json:"id"`
	Title string `json:"title"`
}
