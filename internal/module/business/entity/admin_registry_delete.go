package entity

type AdminDeleteRegistryReq struct {
	Id string `params:"id" validate:"ulid"`
}
