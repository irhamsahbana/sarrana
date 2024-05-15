package domain

import (
	"time"
)

type Country struct {
	Id             int       `db:"id"`
	Name           string    `db:"name"`
	ISO3           *string   `db:"iso3"`
	NumericCode    *string   `db:"numeric_code"`
	ISO2           *string   `db:"iso2"`
	Phonecode      *string   `db:"phonecode"`
	Capital        *string   `db:"capital"`
	Currency       *string   `db:"currency"`
	CurrencyName   *string   `db:"currency_name"`
	CurrencySymbol *string   `db:"currency_symbol"`
	TLD            *string   `db:"tld"`
	Native         *string   `db:"native"`
	Region         *string   `db:"region"`
	RegionId       *int64    `db:"region_id"`
	Subregion      *string   `db:"subregion"`
	SubregionI     *int64    `db:"subregion_id"`
	Nationality    *string   `db:"nationality"`
	Timezones      *string   `db:"timezones"`
	Translations   *string   `db:"translations"`
	Latitude       *float64  `db:"latitude"`
	Longitude      *float64  `db:"longitude"`
	Emoji          *string   `db:"emoji"`
	EmojiU         *string   `db:"emoji_u"`
	CreatedAt      time.Time `db:"created_at"`
	UpdatedAt      time.Time `db:"updated_at"`
	Flag           bool      `db:"flag"`
	WikiDataId     *string   `db:"wiki_data_id"`
}
