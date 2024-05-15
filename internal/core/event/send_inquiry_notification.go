package event

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/core/domain"
	"codebase-app/internal/core/dto"
	"context"
	"encoding/json"
	"time"

	"github.com/rs/zerolog/log"
)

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

func PublishInquiryNotification(req *dto.ProductInquiryRequest, user *domain.User, product *domain.Product, inquiry *domain.ProductInquiry) error {
	var (
		pub     = adapter.Adapters.EmailPublisher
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

	ctx := context.Background()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	_, err = pub.Publish(ctx, SubjectInquiryNotification, payloadByte)
	if err != nil {
		log.Error().Err(err).Msg("events::PublishInquiryNotification - Error while publishing inquiry notification")
		return err
	}

	return nil
}
