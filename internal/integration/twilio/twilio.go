package integtwilio

import (
	"codebase-app/internal/adapter"
	"codebase-app/internal/infrastructure/config"

	"github.com/rs/zerolog/log"
	verify "github.com/twilio/twilio-go/rest/verify/v2"
)

type TwilioIntegrationContract interface {
	SendVerificationCode(phoneNumber string) error
	VerifyCode(phoneNumber, code string) (status string, err error)
}

var _ TwilioIntegrationContract = &integTwilio{}

type integTwilio struct {
}

func NewTwilioIntegration() *integTwilio {
	return &integTwilio{}
}

func (s *integTwilio) SendVerificationCode(phoneNumber string) error {
	params := &verify.CreateVerificationParams{}
	params.SetTo(phoneNumber)
	params.SetChannel("sms")

	resp, err := adapter.Adapters.TwilioClient.VerifyV2.CreateVerification(config.Envs.Twilio.ServiceId, params)
	if err != nil {
		log.Error().Err(err).Msg("twilio::SendVerificationCode - failed to send verification code")
		return err
	}

	if *resp.Status == "failed" {
		log.Error().Err(err).Msg("twilio::SendVerificationCode - failed to send verification code")
		return err
	}

	return nil
}

func (s *integTwilio) VerifyCode(phoneNumber, code string) (string, error) {
	params := &verify.CreateVerificationCheckParams{}
	params.SetTo(phoneNumber)
	params.SetCode(code)

	resp, err := adapter.Adapters.TwilioClient.VerifyV2.CreateVerificationCheck(config.Envs.Twilio.ServiceId, params)
	if err != nil {
		log.Error().Err(err).Msg("twilio::VerifyCode - failed to verify code")
		return "", err
	}

	return *resp.Status, nil

}
