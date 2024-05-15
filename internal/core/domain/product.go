package domain

import "time"

type Product struct {
	Id              int64      `db:"id" json:"id"`
	Ulid            string     `db:"ulid" json:"ulid"`
	UserId          int64      `db:"user_id" json:"user_id"`
	PartNumber      string     `db:"part_number" json:"part_number"`
	Manufacturer    string     `db:"manufacturer" json:"manufacturer"`
	Supplier        string     `db:"supplier" json:"supplier"`
	Description     string     `db:"description" json:"description"`
	AvailableQty    int64      `db:"available_quantity" json:"available_quantity"`
	MinimalOrderQty int64      `db:"minimal_order_quantity" json:"minimal_order_quantity"`
	Price           float64    `db:"price" json:"price"`
	DateCode        string     `db:"date_code" json:"date_code"`
	Packaging       string     `db:"packaging" json:"packaging"`
	SlugPartNumber  string     `db:"slug_part_number" json:"slug_part_number"`
	SlugProduct     string     `db:"slug_product" json:"slug_product"`
	Note            *string    `db:"note" json:"note"`
	DatasheetPath   *string    `db:"datasheet_path" json:"datasheet_path"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at" json:"updated_at"`
	DeletedAt       *time.Time `db:"deleted_at" json:"deleted_at"`
}
