package domain

type Company struct {
	Id      int64   `db:"id"`
	Ulid    string  `db:"ulid"`
	UserId  int64   `db:"user_id"`
	Name    string  `db:"name"`
	Address *string `db:"address"`
	Country *string `db:"country"`
}
