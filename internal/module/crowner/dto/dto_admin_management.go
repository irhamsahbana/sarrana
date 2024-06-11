package dto

import "time"

// list
type ListManagementEventResponse struct {
	Id               string    `json:"id"`
	UserFirstName    string    `json:user_first_name`
	UserLastName     string    `json:user_last_name`
	CommunityId      *string   `json:"community_id"`
	CommunityName    *string   `json:"community_name"`
	Title            string    `json:"title"`
	City             string    `json:"city"`
	Province         string    `json:"province"`
	AcceptanceStatus string    `json:"acceptance_status"`
	IsVisible        bool      `json:"is_visible"`
	Datetime         time.Time `json:"date_time"`
	Price            float64   `json:"price"`
	ImageUrl         string    `json:"image_url"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// details
type DetailManagementEventRequest struct {
	UserId string
	Role   string

	CrownerId string `params:"id" validate:"required,ulid"`
}

type DetailManagementEventResponse struct {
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
	Timezone    string `json:"timezone"`
	Datetime    string `json:"datetime"`
	RsvpCounter int    `json:"rsvp_counter"`
	IntCounter  int    `json:"interest_counter"`
	Price       string `json:"price"`

	Tags []DetailPubEventTag `json:"tags"`
}
