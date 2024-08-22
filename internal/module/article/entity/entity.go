package entity

type ArticleByIdRequest struct { // get article by id and delete article by id
	Id string `params:"id" validate:"ulid"`
}

type GetArticleResponse struct {
	Article
	Body string `json:"body" db:"body"`
}
