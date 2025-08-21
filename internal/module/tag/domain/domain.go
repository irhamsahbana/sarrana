package domain

type Tag struct {
	Id       string  `db:"id"`
	ParentId *string `db:"parent_id"`
	Title    string  `db:"title"`
}
