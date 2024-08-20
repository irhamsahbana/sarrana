package entity

type CreateArticleRequest struct {
	UserId string `validate:"ulid"`
}

type CreateArticleResponse struct {
}
