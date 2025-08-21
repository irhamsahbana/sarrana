package entity

type CreateArticleRequest struct {
	UserId string

	ArticleCategoryId string   `json:"article_category_id" validate:"ulid,exist=article_categories.id"`
	Title             string   `json:"title" validate:"required,max=255"`
	Body              string   `json:"body" validate:"required"`
	Image             string   `json:"image" validate:"base64"`
	Hashtags          []string `json:"hashtags" validate:"required,min=3,max=5,unique_in_slice"`

	// Internal use
	ImageName    string
	ImageUrl     string
	EmbeddedData *string
}

func (r *CreateArticleRequest) RemoveImage() {
	r.Image = ""
}

func (r *CreateArticleRequest) Validate() error {
	return nil
}

type UpdateArticleRequest struct {
	UserId string

	Id                string   `params:"id" validate:"required,ulid,exist=articles.id"`
	ArticleCategoryId string   `json:"article_category_id" validate:"ulid,exist=article_categories.id"`
	Title             string   `json:"title" validate:"required,max=255"`
	Body              string   `json:"body" validate:"required"`
	Image             string   `json:"image" validate:"omitempty,base64"`
	Hashtags          []string `json:"hashtags" validate:"required,min=3,max=5,unique_in_slice"`

	// Internal use
	ImageName    string
	ImageUrl     string
	EmbeddedData *string
}

func (r *UpdateArticleRequest) Validate() error {
	return nil
}

func (r *UpdateArticleRequest) RemoveImage() {
	r.Image = ""
}

type UpsertArticleResponse struct {
	Id string `json:"id"`
}
