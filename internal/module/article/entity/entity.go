package entity

type CreateArticleRequest struct {
	UserId string

	Title string `validate:"required,max=255"`
	Body  string `validate:"required"`
}

type CreateArticleResponse struct {
	Id string `json:"id"`
}
