package entity

type CreateArticleRequest struct {
	UserId string

	ArticleCategoryId string   `json:"article_category_id" validate:"ulid,exist=article_categories.id"`
	Title             string   `json:"title" validate:"required,max=255"`
	Body              string   `json:"body" validate:"required"`
	Image             string   `json:"image" validate:"base64"`
	Tags              []string `json:"tags" validate:"required,dive,ulid,exist=tags.id"`

	// Internal use
	ImageName string
	ImageUrl  string
}

func (r *CreateArticleRequest) RemoveImage() {
	r.Image = ""
}

type UpdateArticleRequest struct {
	UserId string

	Id                string   `params:"id" validate:"required,ulid,exist=articles.id"`
	ArticleCategoryId string   `json:"article_category_id" validate:"ulid,exist=article_categories.id"`
	Title             string   `json:"title" validate:"required,max=255"`
	Body              string   `json:"body" validate:"required"`
	Image             string   `json:"image" validate:"omitempty,base64"`
	Tags              []string `json:"tags" validate:"required,dive,ulid,exist=tags.id"`

	// Internal use
	ImageName string
	ImageUrl  string
}

func (r *UpdateArticleRequest) RemoveImage() {
	r.Image = ""
}

type UpsertArticleResponse struct {
	Id string `json:"id"`
}
