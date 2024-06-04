package domain

type Timezone struct {
	Id        string `db:"id"`
	CountryId string `db:"country_id"`
	TzId      string `db:"tz_identifier"`
	Label     string `db:"label"`
	GmtOffset string `db:"gmt_offset"`
}
