package dto

import (
	"mime/multipart"
	"time"
)

type CreateNewsletterRequest struct {
	UserId  int64                 `validate:"required"`
	Subject string                `form:"subject" validate:"required"`
	Body    string                `form:"body" validate:"required"`
	Img     *multipart.FileHeader `form:"img"`

	ImgFilename *string
	Url         *string
}

type CreateNewsletterResponse struct {
	Subject string  `json:"subject"`
	ImgPath *string `json:"img_path"`
}

type NewsletterDetailRequest struct {
	Id             int64 `params:"id" validate:"required"`
	WithSoftDelete bool  `query:"with_soft_delete"`
}

type NewsletterDetailResponse struct {
	UserId    int64   `json:"user_id"`
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	Subject   string  `json:"subject"`
	Body      string  `json:"body"`
	ImgPath   *string `json:"img_path"`
}

type NewsletterListRequest struct {
	Page           int    `query:"page" validate:"required,min=1"`
	Paginate       int    `query:"paginate" validate:"required,min=1,max=100"`
	Keyword        string `query:"keyword"`
	SortBy         string `query:"sort_by" validate:"oneof=subject created_at"`
	SortType       string `query:"sort_type" validate:"oneof=asc desc"`
	WithSoftDelete bool   `query:"with_soft_delete"`
}

type NewsletterListResponse struct {
	Id        int64     `json:"id"`
	Subject   string    `json:"subject"`
	CreatedAt time.Time `json:"created_at"`
}

type UpdateNewsletterRequest struct {
	Id      int64                 `params:"id" validate:"required"`
	Subject string                `form:"subject" validate:"required"`
	Body    string                `form:"body" validate:"required"`
	Img     *multipart.FileHeader `form:"img"`

	ImgFilename *string
	ImgPath     *string
}

type UpdateNewsletterResponse struct {
	Subject string  `json:"subject"`
	Body    string  `json:"body"`
	ImgPath *string `json:"img_path"`
}

type DeleteNewsletterRequest struct {
	Id int64 `params:"id" validate:"required"`
}

type SendNewsletterRequest struct {
	NewsletterId int64  `json:"newsletter_id" validate:"required"`
	UsersFrom    string `json:"users_from" validate:"oneof=leads product_inquiries users"`
	Parameter    string `json:"parameter" validate:"required"`

	Leads            *SendNewsletterLeadParams
	ProductInquiries *SendNewsletterProductInquiryParams
	Users            *SendNewsletterUserParams
}

type SendNewsletterLeadParams struct {
	SearchKeyword string `json:"search_keyword"`
	SearchResult  string `json:"search_result" validate:"required,oneof=all true false"`
	UserName      string `json:"user_name"`
	UserEmail     string `json:"user_email"`
}

type SendNewsletterProductInquiryParams struct {
	ActionTaken  string `json:"action_taken" validate:"required,oneof=all true false"`
	Email        string `json:"email"`
	Manufacturer string `json:"manufacturer"`
	Name         string `json:"name"`
}

type SendNewsletterUserParams struct {
	Email               string `json:"email"`
	Name                string `json:"name"`
	SubscribeNewsletter string `json:"subscribe_newsletter" validate:"required,oneof=all true false"`
}
