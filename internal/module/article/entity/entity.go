package entity

import "github.com/lib/pq"

type ArticleByIdRequest struct { // get article by id and delete article by id
	Id string `params:"id" validate:"ulid"`
}

type DeleteArticleRequest struct {
	UserId string
	ArticleByIdRequest
}

type GetArticleResponse struct {
	Article
	Body     string         `json:"body" db:"body"`
	Hashtags pq.StringArray `json:"hashtags" db:"hashtags"`
}

type ArticleResult struct {
	Id            string `db:"id"`
	ImageFilename string `db:"image_filename"`
	ImageUrl      string `db:"image_url"`
}

type ArticleCategories struct {
	Id   string `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}

type ArticleTag struct {
	Id    string `json:"id" db:"id"`
	Title string `json:"title" db:"title"`
}
