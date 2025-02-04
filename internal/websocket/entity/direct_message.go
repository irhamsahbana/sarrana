package entity

type DCUser struct {
	Id           string  `json:"id"`
	Name         string  `json:"name" db:"name"`
	ImageUrl     *string `json:"image_url" db:"image_url"`
	Role         string  `json:"role" db:"role"`
	IsRoomMember bool    `json:"is_room_member" db:"is_room_member"`
	RoomId       *string `json:"room_id" db:"room_id"`
}
