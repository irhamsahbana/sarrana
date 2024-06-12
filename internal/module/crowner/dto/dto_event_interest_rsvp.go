package dto

type ListPubEventInterestRequest struct {
	UserId string
	Role   string

	EventId string `params:"id" validate:"required,ulid,exist=crowners.id"` // crowners.id

	Page     int    `query:"page" validate:"required,gte=1"`
	Paginate int    `query:"paginate" validate:"required,gte=1"`
	SortType string `query:"sort_type" validate:"required,oneof=asc desc"`
	SortBy   string `query:"sort_by" validate:"required,oneof=first_name last_name email created_at"`

	WithSoftDeleted bool
}

// SetDefault set default value for request.
// this function will be called after the request is binded and before the validation.
func (p *ListPubEventInterestRequest) SetDefaults() {
	if p.Page < 1 {
		p.Page = 1
	}

	if p.Paginate < 1 {
		p.Paginate = 10
	}

	if p.SortType == "" {
		p.SortType = "desc"
	}

	if p.SortBy == "" {
		p.SortBy = "created_at"
	}
}

type ListPubEventInterestsResponse struct {
	Data []ListPubEventInterests `json:"items"`
	Meta Meta                    `json:"meta"`
}

type ListPubEventInterests struct {
	UserId        string  `json:"user_id"`
	Fname         string  `json:"first_name"`
	Lname         string  `json:"last_name"`
	Email         string  `json:"email"`
	ProfilePicUrl *string `json:"profile_picture_url"`
}

type ListPubEventRsvpsRequest struct {
	UserId string
	Role   string

	EventId string `params:"id" validate:"required,ulid"` // crowners_event_lisitngs.id

	Page     int    `query:"page" validate:"required,gte=1"`
	Paginate int    `query:"paginate" validate:"required,gte=1"`
	SortType string `query:"sort_type" validate:"required,oneof=asc desc"`
	SortBy   string `query:"sort_by" validate:"required,oneof=first_name last_name email created_at"`

	WithSoftDeleted bool
}

// SetDefaults set default values for the request.
// this function will be called after the request is binded and before the validation.
func (r *ListPubEventRsvpsRequest) SetDefaults() {
	if r.Page == 0 {
		r.Page = 1
	}

	if r.Paginate == 0 {
		r.Paginate = 10
	}

	if r.SortType == "" {
		r.SortType = "desc"
	}

	if r.SortBy == "" {
		r.SortBy = "created_at"
	}
}

type ListPubEventRsvpsResponse struct {
	Data []ListPubEventRsvps `json:"items"`

	Meta Meta `json:"meta"`
}

type ListPubEventRsvps struct {
	UserId        string  `json:"user_id"`
	Fname         string  `json:"first_name"`
	Lname         string  `json:"last_name"`
	Email         string  `json:"email"`
	ProfilePicUrl *string `json:"profile_picture_url"`
}
