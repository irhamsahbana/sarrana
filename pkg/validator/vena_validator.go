package validator

import (
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog/log"
)

type Validator struct {
	validator *validator.Validate
}

func NewValidator() *Validator {
	v := validator.New()
	if err := v.RegisterValidation("email_blacklist", emailBlacklist); err != nil {
		log.Fatal().Err(err).Msg("Error while registering email_blacklist validator")
	}
	return &Validator{validator: v}
}

func (v *Validator) Validate(i any) error {
	return v.validator.Struct(i)
}

// blacklist email validator
func emailBlacklist(fl validator.FieldLevel) bool {
	email := fl.Field().String()
	disallowedDomains := []string{"gmail", "yahoo", "outlook", "hotmail", "aol", "live", "inbox", "icloud", "mail", "gmx", "yandex"}

	for _, domain := range disallowedDomains {
		if strings.Contains(email, domain) {
			return false
		}
	}

	return true
}
