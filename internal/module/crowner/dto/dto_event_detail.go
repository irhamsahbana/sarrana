package dto

type DetailPubEventRequest struct {
	UserId string
	Role   string

	EventId string `params:"id" validate:"required,ulid"`

	WithSoftDeleted bool
}

type DetailPubEventResponse struct {
	Id             string  `json:"id"`
	CityId         string  `json:"city_id"`
	ProvinceId     string  `json:"province_id"`
	TimezoneId     string  `json:"timezone_id"`  // timezones
	CommunityId    *string `json:"community_id"` // crowners as communities
	Title          string  `json:"title"`
	City           string  `json:"city"`
	Province       string  `json:"province"`
	TzId           string  `json:"tz_identifier"` // timezones
	GmtOffset      string  `json:"gmt_offset"`    // timezones
	CommunityName  *string `json:"community_name"`
	Address        string  `json:"address"`
	Lat            float64 `json:"latitude"`
	Long           float64 `json:"longitude"`
	About          string  `json:"about"`
	AcceptanceStat string  `json:"acceptance_status"`
	IsVisible      bool    `json:"is_visible"`
	ImageUrl       *string `json:"image_url"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`

	Datetime    string `json:"date_time"`        // crowners_event_listings
	RsvpCounter int    `json:"rsvp_counter"`     // crowners_event_listings
	IntCounter  int    `json:"interest_counter"` // crowners_event_listings
	Price       string `json:"price"`            // crowners_event_listings

	Tags []DetailPubEventTag `json:"tags"`
}

type DetailPubEventTag struct {
	Id    string `json:"id"`
	Title string `json:"title"`
}
