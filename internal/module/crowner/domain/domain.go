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
	Id             string     `db:"id"`
	CityId         string     `db:"city_id"`
	UserId         string     `db:"user_id"`
	ListingType    int        `db:"listing_type"`
	Title          string     `db:"title"`
	Address        string     `db:"address"`
	Lat            float64    `db:"latitude"`
	Long           float64    `db:"longitude"`
	About          string     `db:"about"`
	ImgUrl         *string    `db:"image_url"`
	ImgFilename    *string    `db:"image_filename"`
	AcceptanceStat int        `db:"acceptance_status"`
	IsVisible      bool       `db:"is_visible"`
	CreatedAt      time.Time  `db:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at"`
	DeletedAt      *time.Time `db:"deleted_at"`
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

type CrownerTag struct {
	Id        string `db:"id"`
	CrownerId string `db:"crowner_id"`
	TagId     string `db:"tag_id"`
}
