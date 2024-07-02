package domain

import (
	"time"
)

const (
	// ListingType
	ListingTypeEvent = iota + 1
	ListingTypeCommunity
	ListingTypeCommunityTutor
)

const (
	// AcceptanceStatus
	AcceptanceStatusIdle = iota + 1
	AcceptanceStatusAccepted
	AcceptanceStatusRejected
)

const (
	ListingTypeEventString          = "event"
	ListingTypeCommunityString      = "community"
	ListingTypeCommunityTutorString = "community tutor"
)

const (
	AcceptanceStatusIdleString     = "idle"
	AcceptanceStatusAcceptedString = "accepted"
	AcceptanceStatusRejectedString = "rejected"
)

const (
	RoleSuperAdmin = "superadmin"
	RoleAdmin      = "admin"
	RoleClient     = "client"
)

func AcceptanceStatusString(i int) string {
	switch i {
	case AcceptanceStatusIdle:
		return AcceptanceStatusIdleString
	case AcceptanceStatusAccepted:
		return AcceptanceStatusAcceptedString
	case AcceptanceStatusRejected:
		return AcceptanceStatusRejectedString
	default:
		return "unknown"
	}
}

type Crowner struct {
	Id              string     `db:"id"`
	CityId          string     `db:"city_id"`
	UserId          string     `db:"user_id"`
	ListingType     int        `db:"listing_type"`
	Title           string     `db:"title"`
	Slug            string     `db:"slug"`
	Address         string     `db:"address"`
	Lat             float64    `db:"latitude"`
	Long            float64    `db:"longitude"`
	About           string     `db:"about"`
	ImgUrl          *string    `db:"image_url"`
	ImgFilename     *string    `db:"image_filename"`
	AcceptanceStat  int        `db:"acceptance_status"`
	InterestCounter int        `db:"interest_counter"`
	IsVisible       bool       `db:"is_visible"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
	DeletedAt       *time.Time `db:"deleted_at"`
}

func (c *Crowner) ListingTypeString() string {
	switch c.ListingType {
	case ListingTypeEvent:
		return "event"
	case ListingTypeCommunity:
		return "community"
	case ListingTypeCommunityTutor:
		return "community tutor"
	default:
		return "unknown"
	}
}

func (c *Crowner) SetListingType(l string) {
	switch l {
	case "event":
		c.ListingType = ListingTypeEvent
	case "community":
		c.ListingType = ListingTypeCommunity
	case "community tutor":
		c.ListingType = ListingTypeCommunityTutor
	default:
		c.ListingType = 0
	}
}

func (c *Crowner) AcceptanceStatusString() string {
	switch c.AcceptanceStat {
	case AcceptanceStatusIdle:
		return "idle"
	case AcceptanceStatusAccepted:
		return "accepted"
	case AcceptanceStatusRejected:
		return "rejected"
	default:
		return "unknown"
	}
}

func (c *Crowner) SetAcceptanceStatus(a string) {
	switch a {
	case "idle":
		c.AcceptanceStat = AcceptanceStatusIdle
	case "accepted":
		c.AcceptanceStat = AcceptanceStatusAccepted
	case "rejected":
		c.AcceptanceStat = AcceptanceStatusRejected
	default:
		c.AcceptanceStat = 0
	}
}

type CrownerEventListing struct {
	Id              string    `db:"id"`
	CrownerId       string    `db:"crowner_id"`
	UserId          string    `db:"user_id"`
	CommunityId     *string   `db:"community_id"`
	TimezoneId      string    `db:"timezone_id"`
	ListingType     int       `db:"listing_type"`
	RsvpCounter     int       `db:"rsvp_counter"`
	InterestCounter int       `db:"interest_counter"`
	Price           float64   `db:"price"`
	Datetime        time.Time `db:"date_time"`
}

type TagResult struct {
	Id    string `db:"id"`
	Title string `db:"title"`
}

type UploadFileResult struct {
	Filename string `json:"filename"`
	Url      string `json:"url"`
}

type InterestResult struct {
	Data []InterestResultList

	Page      int
	Paginate  int
	TotalData int
	TotalPage int
}

// CountTotalPage is a method to count the total page of the data.
// It will divide the total data with the paginate (limit data per page) value.
// this function must be called after the TotalData value is set.
func (e *InterestResult) CountTotalPage() {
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

type InterestResultList struct {
	UserId        string  `db:"user_id"`
	Email         string  `db:"email"`
	Fname         string  `db:"first_name"`
	Lname         string  `db:"last_name"`
	ProfilePicUrl *string `db:"profile_picture_url"`
}
