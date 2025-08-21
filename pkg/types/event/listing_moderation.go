package event

type ListingModerationEventPayload struct {
	Id string `json:"id" db:"id"`

	OwnerUserId string  `json:"owner_user_id" db:"owner_user_id"`
	Title       string  `json:"title" db:"title"`
	Description string  `json:"description" db:"description"`
	Hashtags    string  `json:"hashtags" db:"hashtags"`
	ImgURL      *string `json:"image_url" db:"image_url"`
}

func (e *ListingModerationEventPayload) Log() any {
	return map[string]any{
		"id":          e.Id,
		"title":       e.Title,
		"description": e.Description,
		"hashtags":    e.Hashtags,
		"image_url":   e.ImgURL,
	}
}
