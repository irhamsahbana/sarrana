package dto

type MemberListRequest struct {
	Page                int    `query:"page" validate:"required,min=1"`
	Paginate            int    `query:"paginate" validate:"required,min=1,max=500"`
	SortBy              string `query:"sort_by" validate:"oneof=email first_name last_name subscribe_newsletter email_verified_at"`
	SortType            string `query:"sort_type" validate:"oneof=asc desc"`
	Email               string `query:"email"`
	Name                string `query:"name"`
	SubscribeNewsletter string `query:"subscribe_newsletter" validate:"oneof=all true false"`

	WithSoftDelete bool // show all data including soft deleted``
}

type MemberDetailRequest struct {
	Ulid string `params:"ulid" validate:"required"`

	WithSoftDelete bool // show all data including soft deleted
}

type DeleteMemberRequest struct {
	Ulid string `params:"ulid" validate:"required"`
}

type CreateMemberRequest struct {
	FirstName           string `json:"first_name" validate:"required"`
	LastName            string `json:"last_name" validate:"required"`
	Email               string `json:"email" validate:"required,email,email_blacklist"`
	SubscribeNewsletter bool   `json:"subscribe_newsletter"`
}

type UpdateMemberRequest struct {
	Ulid                string `params:"ulid" validate:"required"`
	FirstName           string `json:"first_name" validate:"required"`
	LastName            string `json:"last_name" validate:"required"`
	Email               string `json:"email" validate:"required,email,email_blacklist"`
	SubscribeNewsletter bool   `json:"subscribe_newsletter"`
}

type MemberListResponse struct {
	Ulid                string `json:"ulid"`
	FirstName           string `json:"first_name"`
	LastName            string `json:"last_name"`
	Email               string `json:"email"`
	SubscribeNewsletter bool   `json:"subscribe_newsletter"`
}

type MemberDetailResponse struct {
	FirstName           string `json:"first_name"`
	LastName            string `json:"last_name"`
	Email               string `json:"email"`
	SubscribeNewsletter bool   `json:"subscribe_newsletter"`
}

type CreateMemberResponse struct {
	Ulid                string `json:"ulid"`
	FirstName           string `json:"first_name"`
	LastName            string `json:"last_name"`
	Email               string `json:"email"`
	SubscribeNewsletter bool   `json:"subscribe_newsletter"`
}

type UpdateMemberResponse struct {
	Ulid                string `json:"ulid"`
	FirstName           string `json:"first_name"`
	LastName            string `json:"last_name"`
	Email               string `json:"email"`
	SubscribeNewsletter bool   `json:"subscribe_newsletter"`
}
