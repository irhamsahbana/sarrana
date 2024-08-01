package entity

type GetNotificationsRequest struct {
	UserId string `validate:"required,ulid"`

	Page     int `json:"page" validate:"required"`
	Paginate int `json:"paginate" validate:"required"`
}

func (r *GetNotificationsRequest) SetDefaults() {
	if r.Page < 1 {
		r.Page = 1
	}

	if r.Paginate < 1 {
		r.Paginate = 10
	}
}

type GetNotificationsResponse struct {
	UnreadNotif int         `json:"unread_notifications" db:"unread_notifications"`
	Items       []NotifItem `json:"items"`
	Meta        Meta        `json:"meta"`
}

type NotifItem struct {
	Id      string  `json:"id" db:"id"`
	Title   string  `json:"title" db:"title"`
	Message string  `json:"message" db:"message"`
	Link    *string `json:"link" db:"link"`
	IsRead  bool    `json:"is_read" db:"is_read"`
}

type MarkAllAsReadRequest struct {
	UserId string `validate:"required,ulid"`
}
