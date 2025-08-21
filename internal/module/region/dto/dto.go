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

type ListTimezonesRequest struct {
}

type ListTimezonesResponse struct {
	Id        string `json:"id"`
	TzId      string `json:"tz_identifier"`
	Label     string `json:"label"`
	GmtOffset string `json:"gmt_offset"`
}
