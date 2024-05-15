package dto

type LeadListRequest struct {
	Page          int     `json:"page" validate:"required,min=1"`
	Paginate      int     `json:"paginate" validate:"required"`
	SortBy        string  `json:"sort_by" validate:"required,oneof=search_result search_keyword user_name user_email created_at"`
	SortType      string  `json:"sort_type" validate:"required,oneof=asc desc"`
	SearchKeyword *string `json:"search_keyword"`
	SearchResult  string  `json:"search_result" validate:"required,oneof=true false all"`
	UserName      *string `json:"user_name"`
	UserEmail     *string `json:"user_email"`
}

type LeadListResponse struct {
	Ulid          string `json:"ulid"`
	SearchKeyword string `json:"search_keyword"`
	SearchResult  bool   `json:"search_result"`
	UserId        int64  `json:"user_id"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	Email         string `json:"email"`
}

type LeadDetailResponse struct {
	Ulid          string `json:"ulid"`
	SearchKeyword string `json:"search_keyword"`
	SearchResult  string `json:"search_result"`
	UserId        int64  `json:"user_id"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	Email         string `json:"email"`
}
