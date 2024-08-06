package entity

import "time"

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

	// crowner
	EntityId         *string `json:"entity_id" db:"entity_id"`
	EntityType       string  `json:"entity_type" db:"entity_type"`
	EntityPictureUrl *string `json:"entity_picture_url" db:"entity_picture_url"`

	// notifier
	NUserId     *string `json:"notifier_user_id" db:"notifier_user_id"`
	NFName      *string `json:"notifier_first_name" db:"notifier_first_name"`
	NLName      *string `json:"notifier_last_name" db:"notifier_last_name"`
	NProfilePic *string `json:"notifier_profile_picture_url" db:"notifier_profile_picture_url"`

	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type MarkAllAsReadRequest struct {
	UserId string `validate:"required,ulid"`
}
