package validator

import (
	"codebase-app/internal/adapter"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	// "github.com/go-playground/locales/en"
	// ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	// en_translations "github.com/go-playground/validator/v10/translations/en"
	"github.com/rs/zerolog/log"
)

type Validator struct {
	// trans     ut.Translator
	validator *validator.Validate
}

func NewValidator() *Validator {
	validatorCustom := &Validator{}

	// en := en.New()
	// uni := ut.New(en, en)
	// trans, _ := uni.GetTranslator("en")

	v := validator.New()
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		var name string

		name = strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]

		if name == "" {
			name = strings.SplitN(fld.Tag.Get("query"), ",", 2)[0]
		}

		if name == "" {
			name = strings.SplitN(fld.Tag.Get("form"), ",", 2)[0]
		}

		if name == "" {
			name = strings.SplitN(fld.Tag.Get("params"), ",", 2)[0]
		}

		if name == "" {
			name = strings.SplitN(fld.Tag.Get("prop"), ",", 2)[0]
		}

		if name == "-" {
			return ""
		}

		return name
	})

	// en_translations.RegisterDefaultTranslations(v, trans)
	if err := v.RegisterValidation("email_blacklist", isEmailBlacklist); err != nil {
		log.Fatal().Err(err).Msg("Error while registering email_blacklist validator")
	}
	if err := v.RegisterValidation("strong_password", isStrongPassword); err != nil {
		log.Fatal().Err(err).Msg("Error while registering strong_password validator")
	}
	if err := v.RegisterValidation("exist", isExist); err != nil {
		log.Fatal().Err(err).Msg("Error while registering exist validator")
	}
	if err := v.RegisterValidation("unique_in_slice", isUniqueInSlice); err != nil {
		log.Fatal().Err(err).Msg("Error while registering unique validator")
	}
	if err := v.RegisterValidation("canadian_phone_number", isCanadianPhoneNumber); err != nil {
		log.Fatal().Err(err).Msg("Error while registering canadian_phone_number validator")
	}

	validatorCustom.validator = v
	// validatorCustom.trans = trans

	return validatorCustom
}

func (v *Validator) Validate(i any) error {
	return v.validator.Struct(i)
}

// blacklist email validator
func isEmailBlacklist(fl validator.FieldLevel) bool {
	email := fl.Field().String()
	disallowedDomains := []string{"gmail", "yahoo", "outlook", "hotmail", "aol", "live", "inbox", "icloud", "mail", "gmx", "yandex"}

	for _, domain := range disallowedDomains {
		if strings.Contains(email, domain) {
			return false
		}
	}

	return true
}

func isStrongPassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()
	if len(password) < 12 {
		return false
	}

	hasUppercase := false
	hasLowercase := false
	hasNumber := false

	for _, char := range password {
		switch {
		case char >= 'A' && char <= 'Z':
			hasUppercase = true
		case char >= 'a' && char <= 'z':
			hasLowercase = true
		case char >= '0' && char <= '9':
			hasNumber = true
		}
	}

	return hasUppercase && hasLowercase && hasNumber
}

func isExist(fl validator.FieldLevel) bool {
	db := adapter.Adapters.CrownersPostgres
	fieldValue := fl.Field().String()
	tagValue := fl.Param()

	// Split the tag value by "."
	parts := strings.Split(tagValue, ".")

	// Ensure the tag value has two parts
	if len(parts) != 2 {
		return false
	}

	// Get the value of the first and second parts from the field
	table := parts[0]
	column := parts[1]

	// Check if the value exists in the column
	query := fmt.Sprintf("SELECT %s FROM %s WHERE %s = $1", column, table, column)
	result := make(map[string]any)

	err := db.QueryRowx(query, fieldValue).MapScan(result)
	if err != nil {
		log.Warn().Err(err).Any("query", query).Msg("Error while querying the database")
		return false
	}

	return true
}

func isUniqueInSlice(fl validator.FieldLevel) bool {
	// Get the slice from the FieldLevel interface
	val := fl.Field()

	// Ensure the field is a slice
	if val.Kind() != reflect.Slice {
		return false
	}

	// Use a map to check for duplicates
	elements := make(map[interface{}]bool)
	for i := 0; i < val.Len(); i++ {
		elem := val.Index(i).Interface()
		if _, found := elements[elem]; found {
			return false // Duplicate found
		}
		elements[elem] = true
	}
	return true
}

func isCanadianPhoneNumber(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	// Regex for Canadian phone number
	regex := regexp.MustCompile(`^\+1\d{10}$`)
	if !regex.MatchString(phone) {
		return false
	}

	// List of valid area codes in Canada
	validAreaCodes := map[string]bool{
		"204": true, "236": true, "249": true, "250": true, "289": true,
		"306": true, "343": true, "365": true, "403": true, "416": true,
		"418": true, "431": true, "437": true, "438": true, "450": true,
		"506": true, "514": true, "519": true, "579": true, "581": true,
		"587": true, "604": true, "613": true, "639": true, "647": true,
		"672": true, "705": true, "709": true, "778": true, "782": true,
		"807": true, "819": true, "825": true, "867": true, "873": true,
		"902": true, "905": true,
	}

	// Get the area code from the phone number
	areaCode := phone[2:5]

	// Check if the area code is valid
	return validAreaCodes[areaCode]
}
