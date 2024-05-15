package ports

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"
	"sync"
)

const (
	SubjectPasswordReset          = "email.password-reset"       // SendPasswordReset is a subject for sending password reset email
	SubjectEmailVerification      = "email.verification"         // SendEmailVerification is a subject for sending email verification
	SubjectInquiryNotification    = "email.inquiry-notification" // SendInquiryNotification is a subject for sending inquiry notification
	SubjectExcelProductProcessing = "excel.bulk-products"
)

type EventRepository interface {
	PublishExcelProductProcessing(ctx context.Context, excelFileId int64, userId int64, url string) error
	PublishInquiryNotification(ctx context.Context, r *dto.ProductInquiryRequest, user *domain.User, p *domain.Product, i *domain.ProductInquiry) error
	PublishPasswordReset(ctx context.Context, u *domain.User, t *domain.PasswordResetToken) error
	PublishEmailVerification(ctx context.Context, u *domain.User, t *domain.EmailVerificationToken) error
	PublishEmailNewsletter(ctx context.Context, wg *sync.WaitGroup, email, subject, body string, imgPath *string) error
	PublishEmailRegisterNotification(ctx context.Context, email string) error
}
