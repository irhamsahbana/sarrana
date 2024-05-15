package dto

import "time"

type ProductInquiryRequest struct {
	UserId      int64    `json:"user_id" validate:"required"`
	SlugProduct *string  `json:"slug_product"`
	PartNumber  string   `json:"part_number" validate:"required"`
	Country     string   `json:"country" validate:"required"`
	Quantity    int64    `json:"quantity" validate:"required"`
	TargetPrice *float64 `json:"target_price"`
	Phone       *string  `json:"phone"`
	Message     *string  `json:"message"`
}

type ProductInquiryResponse struct {
	SlugProduct string  `json:"slug_product,omitempty"`
	PartNumber  string  `json:"part_number"`
	Country     string  `json:"country"`
	Quantity    int64   `json:"quantity"`
	Phone       *string `json:"phone"`
	Message     *string `json:"message"`
}

type RFQrequest struct {
	FirstName   string   `json:"first_name" validate:"required"`
	LastName    string   `json:"last_name" validate:"required"`
	Email       string   `json:"email" validate:"required,email,email_blacklist"`
	Company     string   `json:"company" validate:"required"`
	PartNumber  string   `json:"part_number" validate:"required"`
	Country     string   `json:"country" validate:"required"`
	Quantity    int64    `json:"quantity" validate:"required"`
	TargetPrice *float64 `json:"target_price"`
	Phone       *string  `json:"phone"`
	Message     *string  `json:"message"`
}

type RFQResponse struct {
	SlugProduct string  `json:"slug_product,omitempty"`
	PartNumber  string  `json:"part_number"`
	Country     string  `json:"country"`
	Quantity    int64   `json:"quantity"`
	Phone       *string `json:"phone"`
	Message     *string `json:"message"`
}

type HotProductInquiryRequest struct {
	Take int64 `json:"take" validate:"required,min=1"`
}

type HotProductInquiryResponse struct {
	PartNumber     string `json:"part_number"`
	SlugProduct    string `json:"slug_product"`
	SlugPartNumber string `json:"slug_part_number"`
}

type AdminProductInquiryListRequest struct {
	Page         int    `json:"page" query:"page" validate:"required,min=1"`
	Paginate     int    `json:"paginate" query:"paginate" validate:"required,min=1,max=100"`
	SortBy       string `json:"sort_by" query:"sort_by" validate:"required,oneof=first_name email part_number manufacturer supplier action_taken created_at"`
	SortType     string `json:"sort_type" query:"sort_type" validate:"required,oneof=asc desc"`
	ActionTaken  string `json:"action_taken" query:"action_taken" validate:"required,oneof=all true false"`
	Email        string `json:"email" query:"email"`
	PartNumber   string `json:"part_number" query:"part_number"`
	Manufacturer string `json:"manufacturer" query:"manufacturer"`
	Supplier     string `json:"supplier" query:"supplier"`
	Country      string `json:"country" query:"country"`
	Name         string `json:"name" query:"name"`
}
type AdminProductInquiryListResponse struct {
	Ulid         string    `json:"ulid"`
	UserId       int64     `json:"user_id"`
	ProductUlid  *string   `json:"product_ulid"` //product
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Email        string    `json:"email"`
	PartNumber   *string   `json:"part_number"`
	Manufacturer *string   `json:"manufacturer"`
	Supplier     *string   `json:"supplier"`
	ActionTaken  bool      `json:"action_taken"`
	Country      string    `json:"country"`
	CreatedAt    time.Time `json:"created_at"`
}

type AdminProductInquiryDetailResponse struct {
	UserId       int64     `json:"user_id"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Email        string    `json:"email"` //user end
	ProductUlid  *string   `json:"product_ulid"`
	PartNumber   *string   `json:"part_number"`
	Manufacturer *string   `json:"manufacturer"`
	Supplier     *string   `json:"supplier"`
	Description  *string   `json:"description"`
	AvailableQty *int64    `json:"available_quantity"`
	MinOrderQty  *int64    `json:"minimal_order_quantity"`
	DateCode     *string   `json:"date_code"`
	Packaging    *string   `json:"packaging"`
	Price        *float64  `json:"price"` //product end
	Quantity     int64     `json:"quantity"`
	Country      string    `json:"country"`
	Phone        *string   `json:"phone"`
	Message      *string   `json:"message"`
	TargetPrice  float64   `json:"target_price"`
	ActionTaken  bool      `json:"action_taken"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"` //inquiry end
}

type AdminProductInquiryTakeActionRequest struct {
	Ulid           string `json:"ulid" params:"ulid" validate:"required"`
	ActionRequired bool   `json:"action_required"`
}
