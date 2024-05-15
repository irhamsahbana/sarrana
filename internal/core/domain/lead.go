package domain

import "time"

type Lead struct {
	Id             string     `db:"id"`
	Ulid           string     `db:"ulid"`
	UserId         int64      `db:"user_id"`
	SearchKeyword  string     `db:"search_keyword"`
	SearchResult   string     `db:"search_result"`
	IsProductFound bool       `db:"is_product_found"`
	CreatedAt      time.Time  `db:"created_at"`
	UpdatedAt      time.Time  `db:"updated_at"`
	DeletedAt      *time.Time `db:"deleted_at"`
}

// join with user
type LeadWithUser struct {
	Total         int64  `db:"total"`
	Ulid          string `db:"ulid"`
	SearchKeyword string `db:"search_keyword"`
	SearchResult  bool   `db:"is_product_found"`
	UserId        int64  `db:"user_id"`
	FirstName     string `db:"first_name"` // from user
	LastName      string `db:"last_name"`  // from user
	Email         string `db:"email"`      // from user
}
