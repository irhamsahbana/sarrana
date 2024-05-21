package dto

type ListStatesRequest struct {
	CountryId string `json:"country_id"`
}

type ListStatesResponse struct {
	Id        string  `json:"id"`
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type ListCitiesRequest struct {
	StateId string `json:"state_id"`
}

type ListCitiesResponse struct {
	Id        string  `json:"id"`
	Name      string  `json:"name"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
