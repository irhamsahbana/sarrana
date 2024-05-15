package domain

import "time"

type ProductInquiry struct {
	Id          int64      `db:"id"`
	Ulid        string     `db:"ulid"`
	UserId      int64      `db:"user_id"`
	ProductUlid *string    `db:"product_ulid"`
	PartNumber  string     `db:"part_number"`
	Quantity    int64      `db:"quantity"`
	TargetPrice float64    `db:"target_price"`
	Country     string     `db:"country"`
	Phone       *string    `db:"phone"`
	Message     *string    `db:"message"`
	ActionTaken bool       `db:"action_taken"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
	DeletedAt   *time.Time `db:"deleted_at"`
}

type ProductInquiryWithProductAndUser struct {
	Total        int64     `db:"total"`
	Ulid         string    `db:"ulid"`
	UserId       int64     `db:"user_id"`
	FirstName    string    `db:"first_name"`
	LastName     string    `db:"last_name"`
	Email        string    `db:"email"` // end user
	ProductUlid  *string   `db:"product_ulid"`
	PartNumber   *string   `db:"part_number"`
	Manufacturer *string   `db:"manufacturer"`
	Supplier     *string   `db:"supplier"` // end product
	ActionTaken  bool      `db:"action_taken"`
	Country      string    `db:"country"`
	CreatedAt    time.Time `db:"created_at"` // end inquiry
}

type ProductInquiryDetail struct {
	UserId       int64     `db:"user_id"`
	FirstName    string    `db:"first_name"`
	LastName     string    `db:"last_name"`
	Email        string    `db:"email"` //user end
	ProductUlid  *string   `db:"product_ulid"`
	PartNumber   *string   `db:"part_number"`
	Manufacturer *string   `db:"manufacturer"`
	Supplier     *string   `db:"supplier"`
	Description  *string   `db:"description"`
	AvailableQty *int64    `db:"available_quantity"`
	MinOrderQty  *int64    `db:"minimal_order_quantity"`
	DateCode     *string   `db:"date_code"`
	Packaging    *string   `db:"packaging"`
	Price        *float64  `db:"price"` // end product
	Quantity     int64     `db:"quantity"`
	Country      string    `db:"country"`
	Phone        *string   `db:"phone"`
	Message      *string   `db:"message"`
	TargetPrice  float64   `db:"target_price"`
	ActionTaken  bool      `db:"action_taken"`
	CreatedAt    time.Time `db:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"` // end inquiry
}
