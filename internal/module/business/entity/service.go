package entity

type GetServicesReq struct {
	IsAccepted bool `json:"is_accepted"`
}

type Service struct {
	Id         string `json:"id" db:"id"`
	Name       string `json:"name" db:"name"`
	IsAccepted bool   `json:"is_accepted" db:"is_accepted"`
}
