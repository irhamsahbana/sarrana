package entity

type CreateAdminRegistryDocsRequest struct {
	UserId     string `json:"user_id" validate:"required,ulid"`
	RegistryId string `params:"id" validate:"required,ulid"`

	Msg string `json:"message" validate:"required,min=10"`
}
