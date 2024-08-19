package entity

type UserProfileRequest struct {
	ProfileUserId string `params:"user_id" validate:"ulid"`
}

type UserProfileResponse struct {
	Id           string  `json:"id" db:"id"`
	Fname        string  `json:"first_name" db:"first_name"`
	Lname        string  `json:"last_name" db:"last_name"`
	ProfilPicUrl *string `json:"profile_picture_url" db:"profile_picture_url"`
	About        *string `json:"about" db:"about"`
	Province     *string `json:"province" db:"province"`
	City         *string `json:"city" db:"city"`
}
