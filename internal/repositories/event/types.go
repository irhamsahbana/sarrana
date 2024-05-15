package event

import "github.com/nats-io/nats.go/jetstream"

const (
	SubjectPasswordReset             = "email.password-reset"        // SendPasswordReset is a subject for sending password reset email
	SubjectEmailVerification         = "email.verification"          // SendEmailVerification is a subject for sending email verification
	SubjectInquiryNotification       = "email.inquiry-notification"  // SendInquiryNotification is a subject for sending inquiry notification
	SubjectEmailNewsletter           = "email.newsletter"            // SendEmailNewsletter is a subject for sending email newsletter
	SubjectEmailRegisterNotification = "email.register-notification" // SendEmailRegisterNotification is a subject for sending email register notification
	SubjectExcelProductProcessing    = "excel.bulk-products"
)

type Option func(repository *EventRepository)

type PasswordResetPayload struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

type InquiryNotificationPayload struct {
	InquirerEmail string
	PartNumber    string
	Manufacturer  string
	Qty           int64
	TargetPrice   float64
	Country       string
	Phone         *string
	Message       *string
}

type ExcelProductPayload struct {
	ExcelFileId int64  `json:"excel_file_id"`
	UserId      int64  `json:"user_id"`
	Url         string `json:"url"`
}

type EmailVerificationPayload struct {
	Email string `json:"email"`
	Token string `json:"token"`
}

type EmailNewsletterPayload struct {
	ImgUrl  *string `json:"img_url"`
	Subject string  `json:"subject"`
	Body    string  `json:"body"`
	Email   string  `json:"email"`
}

type EventRepository struct {
	EmailPublisher        jetstream.Publisher
	ExcelProductPublisher jetstream.Publisher
}

type EmailRegisterNotificationPayload struct {
	Email string `json:"email"`
}
