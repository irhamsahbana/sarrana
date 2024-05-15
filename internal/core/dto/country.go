package dto

type CountryResponse struct {
	Id        int     `json:"id"`
	Name      string  `json:"name"`
	Phonecode *string `json:"phonecode"`
	NameCode  *string `json:"namecode"`
}
