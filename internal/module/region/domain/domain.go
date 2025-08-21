package domain

import "time"

type Country struct {
	OldId int64 `db:"old_id"`

	Id             string    `db:"id"`
	Name           string    `db:"name"`
	Iso3           string    `db:"iso3"`
	NumericCode    string    `db:"numeric_code"`
	Iso2           string    `db:"iso2"`
	Phonecode      string    `db:"phonecode"`
	Capital        string    `db:"capital"`
	Currency       string    `db:"currency"`
	CurrencyName   string    `db:"currency_name"`
	CurrencySymbol string    `db:"currency_symbol"`
	Tld            string    `db:"tld"`
	Native         *string   `db:"native"`
	Region         string    `db:"region"`
	RegionId       *int64    `db:"region_id"`
	Subregion      string    `db:"subregion"`
	SubregionId    *int64    `db:"subregion_id"`
	Nationality    string    `db:"nationality"`
	Timezones      string    `db:"timezones"`
	Translations   string    `db:"translations"`
	Latitude       float64   `db:"latitude"`
	Longitude      float64   `db:"longitude"`
	Emoji          string    `db:"emoji"`
	EmojiU         string    `db:"emoji_u"`
	Flag           bool      `db:"flag"`
	WikiDataId     *string   `db:"wiki_data_id"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
}

type State struct {
	OldId        int64 `db:"old_id"`
	OldCountryId int64 `db:"old_country_id"`

	Id          string    `db:"id"`
	CountryId   string    `db:"country_id"`
	Name        string    `db:"name"`
	CountryCode string    `db:"country_code"`
	FipsCode    *string   `db:"fips_code"`
	Iso2        string    `db:"iso2"`
	Types       *string   `db:"type"`
	Latitude    float64   `db:"latitude"`
	Longitude   float64   `db:"longitude"`
	Flag        bool      `db:"flag"`
	WikiDataId  *string   `db:"wiki_data_id"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

type City struct {
	OldId        int64 `db:"old_id"`
	OldStateId   int64 `db:"old_state_id"`
	OldCountryId int64 `db:"old_country_id"`

	Id          string    `db:"id"`
	CountryId   string    `db:"country_id"`
	StateId     string    `db:"state_id"`
	Name        string    `db:"name"`
	StateCode   string    `db:"state_code"`
	CountryCode string    `db:"country_code"`
	Latitude    float64   `db:"latitude"`
	Longitude   float64   `db:"longitude"`
	Flag        bool      `db:"flag"`
	WikiDataId  *string   `db:"wiki_data_id"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}
