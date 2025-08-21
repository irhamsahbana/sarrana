package entity

type DeleteServiceReq struct {
	Id string `params:"id" validate:"ulid"`
}
