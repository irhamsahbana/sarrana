package event

import (
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"codebase-app/internal/core/ports"
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog/log"
)

func NewEventRepository(opts ...Option) ports.EventRepository {
	r := &EventRepository{}

	for o := range opts {
		opt := opts[o]
		opt(r)
	}

	return r
}

func WithEmailPublisher(publisher jetstream.Publisher) Option {
	return func(r *EventRepository) {
		r.EmailPublisher = publisher
	}
}

func WithExcelProductPublisher(publisher jetstream.Publisher) Option {
	return func(r *EventRepository) {
		r.ExcelProductPublisher = publisher
	}
}

func (r *EventRepository) PublishEmailNewsletter(ctx context.Context, wg *sync.WaitGroup, email, subject, body string, imgPath *string) error {
	var (
		pub = r.EmailPublisher
	)
	defer wg.Done()

	payload := &EmailNewsletterPayload{
		Email:   email,
		Subject: subject,
		Body:    body,
		ImgUrl:  imgPath,
	}

	payloadByte, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Msg("events::PublishEmailNewsletter - Error while marshalling payload")
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err = pub.Publish(ctx, SubjectEmailNewsletter, payloadByte)
	if err != nil {
		log.Error().Err(err).Msg("events::PublishEmailNewsletter - Error while publishing email newsletter")
		return err
	}

	return nil
}

func (r *EventRepository) PublishExcelProductProcessing(ctx context.Context, excelFileId int64, userId int64, url string) error {
	var (
		pub     = r.ExcelProductPublisher
		payload = ExcelProductPayload{
			ExcelFileId: excelFileId,
			UserId:      userId,
			Url:         url,
		}
	)

	payloadByte, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Msg("events::PublishExcelProductProcessing - Error while marshalling payload")
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err = pub.Publish(ctx, SubjectExcelProductProcessing, payloadByte)
	if err != nil {
		log.Error().Err(err).Msg("events::PublishExcelProductProcessing - Error while publishing excel product processing")
		return err
	}

	return nil
}

func (r *EventRepository) PublishInquiryNotification(ctx context.Context, req *dto.ProductInquiryRequest, user *domain.User, product *domain.Product, inquiry *domain.ProductInquiry) error {
	var (
		pub     = r.EmailPublisher
		payload = InquiryNotificationPayload{
			InquirerEmail: user.Email,
			PartNumber:    product.PartNumber,
			Manufacturer:  product.Manufacturer,
			Qty:           inquiry.Quantity,
			TargetPrice:   inquiry.TargetPrice,
			Country:       inquiry.Country,
			Phone:         inquiry.Phone,
			Message:       inquiry.Message,
		}
	)

	if product.PartNumber == "" {
		payload.PartNumber = req.PartNumber
	}

	payloadByte, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Msg("events::PublishInquiryNotification - Error while marshalling payload")
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err = pub.Publish(ctx, SubjectInquiryNotification, payloadByte)
	if err != nil {
		log.Error().Err(err).Msg("events::PublishInquiryNotification - Error while publishing inquiry notification")
		return err
	}

	return nil
}

func (r *EventRepository) PublishPasswordReset(ctx context.Context, user *domain.User, token *domain.PasswordResetToken) error {
	var (
		pub     = r.EmailPublisher
		payload = PasswordResetPayload{
			Email: user.Email,
			Token: token.Token,
		}
	)

	payloadByte, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Msg("events::SendPasswordReset - Error while marshalling payload")
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err = pub.Publish(ctx, SubjectPasswordReset, payloadByte)
	if err != nil {
		log.Error().Err(err).Msg("events::SendPasswordReset - Error while publishing password reset")
		return err
	}

	return nil
}

func (r *EventRepository) PublishEmailVerification(ctx context.Context, user *domain.User, token *domain.EmailVerificationToken) error {
	var (
		pub     = r.EmailPublisher
		payload = EmailVerificationPayload{
			Email: user.Email,
			Token: token.Token,
		}
	)

	payloadByte, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Msg("events::SendEmailVerification - Error while marshalling payload")
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_, err = pub.Publish(ctx, SubjectEmailVerification, payloadByte)
	if err != nil {
		log.Error().Err(err).Msg("events::SendEmailVerification - Error while publishing email verification")
		return err
	}

	return nil
}

func (r *EventRepository) PublishEmailRegisterNotification(ctx context.Context, email string) error {
	var (
		pub     = r.EmailPublisher
		payload = &EmailRegisterNotificationPayload{
			Email: email,
		}
	)

	payloadByte, err := json.Marshal(payload)
	if err != nil {
		log.Error().Err(err).Msg("events::PublishRegisterNotification - Error while marshalling payload")
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err = pub.Publish(ctx, SubjectEmailRegisterNotification, payloadByte)
	if err != nil {
		log.Error().Err(err).Msg("events::PublishRegisterNotification - Error while publishing register notification")
		return err
	}

	return nil
}
