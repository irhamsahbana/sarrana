package entity

const (
	TOPIC_NOTIFICATION_FOR_SUPERADMIN = "notification_for_superadmin"
)

type NotifyUserRequest struct {
	NotifiedUserId string `json:"notified_user_id" validate:"required,ulid"`
	NotifierUserId string `json:"notifier_user_id" validate:"required,ulid"`

	Title   string `json:"title" validate:"required"`
	Body    string `json:"body" validate:"required"`
	Link    string `json:"link" validate:"omitempty,url"`
	Payload string `json:"payload" validate:"omitempty,json"`
}

type NotificationRequest struct {
	NotificationId string `json:"notification_id" validate:"required,ulid"`
	Payload        string `json:"payload" validate:"required,json"`
}

type NotifyTopicRequest struct {
	Topic string `json:"topic" validate:"required"`

	Title   string `json:"title" validate:"required"`
	Body    string `json:"body" validate:"required"`
	Link    string `json:"link" validate:"omitempty,url"`
	Payload string `json:"payload" validate:"omitempty,json"`
}
