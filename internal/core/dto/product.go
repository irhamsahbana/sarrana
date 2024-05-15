package dto

// CLIENT REQUEST
type ProductListRequest struct {
	Page     int    `json:"page" query:"page" validate:"required,min=1"`
	Paginate int    `json:"paginate" query:"paginate" validate:"required,min=1,max=50"`
	SortBy   string `json:"sort_by" query:"sort_by" validate:"required"`
	SortType string `json:"sort_type" query:"sort_type" validate:"required,oneof=asc desc"`
	Keyword  string `json:"keyword" query:"keyword"`
}

type ProductListResponse struct {
	SlugProduct    string `json:"slug_product"`
	SlugPartNumber string `json:"slug_part_number"`
	PartNumber     string `json:"part_number"`
	Manufacturer   string `json:"manufacturer"`
	Description    string `json:"description"`
	AvailableQty   int64  `json:"available_quantity"`
}

type ProductSuggestionRequest struct {
	Take    int    `json:"take" validate:"required,min=1,max=10"`
	Keyword string `json:"keyword" validate:"required,min=2"`
}

type ProductSuggestionResponse struct {
	PartNumber     string `json:"part_number"`
	SlugProduct    string `json:"slug_product"`
	SlugPartNumber string `json:"slug_part_number"`
}

type ProductDetailRequest struct {
	SlugProduct    string `json:"slug_product" params:"slug_product" validate:"required"`
	WithSoftDelete bool   `query:"with_soft_delete"`
}

type ProductDetailResponse struct {
	PartNumber     string `json:"part_number"`
	Description    string `json:"description"`
	DateCode       string `json:"date_code"`
	Packaging      string `json:"packaging"`
	Manufacturer   string `json:"manufacturer"`
	AvailableQty   int64  `json:"available_quantity"`
	SlugPartNumber string `json:"slug_part_number"`
	SlugProduct    string `json:"slug_product"`
}

// ADMIN REQUEST
type AdminProductListRequest struct {
	Page     int    `json:"page" query:"page" validate:"required,min=1"`
	Paginate int    `json:"paginate" query:"paginate" validate:"required,min=1,max=100"`
	SortBy   string `json:"sort_by" query:"sort_by" validate:"required,oneof=part_number manufacturer supplier packaging available_quantity minimal_order_quantity date_code"`
	SortType string `json:"sort_type" query:"sort_type" validate:"required,oneof=asc desc"`
	Keyword  string `json:"keyword" query:"keyword"`
}

type AdminProductListResponse struct {
	Ulid            string `json:"ulid"`
	PartNumber      string `json:"part_number"`
	Manufacturer    string `json:"manufacturer"`
	Supplier        string `json:"supplier"`
	Packaging       string `json:"packaging"`
	AvailableQty    int64  `json:"available_quantity"`
	MinimalOrderQty int64  `json:"minimal_order_quantity"`
	DateCode        string `json:"date_code"`
}

type AdminProductDetailRequest struct {
	Ulid           string `params:"ulid" validate:"required"`
	WithSoftDelete bool   `query:"with_soft_delete"`
}

type AdminProductDetailResponse struct {
	Ulid            string  `json:"ulid"`
	PartNumber      string  `json:"part_number"`
	Manufacturer    string  `json:"manufacturer"`
	Supplier        string  `json:"supplier"`
	Description     string  `json:"description"`
	AvailableQty    int64   `json:"available_quantity"`
	MinimalOrderQty int64   `json:"minimal_order_quantity"`
	Price           float64 `json:"price"`
	DateCode        string  `json:"date_code"`
	Packaging       string  `json:"packaging"`
	Note            *string `json:"note"`
	DatasheetPath   *string `json:"datasheet_path"`
}

type AdminDeleteProductRequest struct {
	Ulid string `params:"ulid" validate:"required"`
}

type AdminCreateProductRequest struct {
	UserId          int64
	PartNumber      string  `json:"part_number" validate:"required"`
	Manufacturer    string  `json:"manufacturer" validate:"required"`
	Supplier        string  `json:"supplier" validate:"required"`
	Description     string  `json:"description" validate:"required"`
	AvailableQty    int64   `json:"available_quantity"`
	MinimalOrderQty int64   `json:"minimal_order_quantity"`
	Price           float64 `json:"price"`
	DateCode        string  `json:"date_code"`
	Packaging       string  `json:"packaging"`
	Note            string  `json:"note"`
}

type AdminCreateProductResponse struct {
	Ulid            string  `json:"ulid"`
	PartNumber      string  `json:"part_number"`
	Manufacturer    string  `json:"manufacturer"`
	Supplier        string  `json:"supplier"`
	Description     string  `json:"description"`
	AvailableQty    int64   `json:"available_quantity"`
	MinimalOrderQty int64   `json:"minimal_order_quantity"`
	Price           float64 `json:"price"`
	DateCode        string  `json:"date_code"`
	Packaging       string  `json:"packaging"`
	Note            string  `json:"note"`
}

type AdminUpdateProductRequest struct {
	Ulid            string  `params:"ulid" validate:"required"`
	PartNumber      string  `json:"part_number" validate:"required"`
	Manufacturer    string  `json:"manufacturer" validate:"required"`
	Supplier        string  `json:"supplier" validate:"required"`
	Description     string  `json:"description" validate:"required"`
	AvailableQty    int64   `json:"available_quantity"`
	MinimalOrderQty int64   `json:"minimal_order_quantity"`
	Price           float64 `json:"price"`
	DateCode        string  `json:"date_code"`
	Packaging       string  `json:"packaging"`
	Note            *string `json:"note"`
}

type AdminUpdateProductResponse struct {
	PartNumber      string  `json:"part_number"`
	Manufacturer    string  `json:"manufacturer"`
	Supplier        string  `json:"supplier"`
	Description     string  `json:"description"`
	AvailableQty    int64   `json:"available_quantity"`
	MinimalOrderQty int64   `json:"minimal_order_quantity"`
	Price           float64 `json:"price"`
	DateCode        string  `json:"date_code"`
	Packaging       string  `json:"packaging"`
	Note            *string `json:"note"`
}
