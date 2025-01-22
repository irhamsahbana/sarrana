package adapter

import "github.com/twilio/twilio-go"

func WithTwilioClient() Option {
	return func(a *Adapter) {
		a.TwilioClient = twilio.NewRestClient()
	}
}
