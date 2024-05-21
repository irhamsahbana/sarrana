package errmsg

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

func errorValidationHandler[T comparable](err error, payload *T) (int, map[string][]string) {
	var (
		errorMessages = make(map[string][]string)
		code          = 400
	)

	for _, err := range err.(validator.ValidationErrors) {
		var (
			// Get the JSON tag name
			namespace  = err.StructNamespace()
			fieldParts = strings.Split(namespace, ".")
			fieldName  = fieldParts[len(fieldParts)-1]
			field, _   = reflect.TypeOf(payload).Elem().FieldByName(fieldName)

			jsonTag   = field.Tag.Get("json")
			formTag   = field.Tag.Get("form")
			queryTag  = field.Tag.Get("query")
			paramsTag = field.Tag.Get("params")
			idTag     string

			value = err.Value()

			// Get the error message
		)

		idTag = jsonTag
		idTagName := strings.ReplaceAll(idTag, "_", " ")
		if formTag != "" {
			idTag = formTag
		}
		if queryTag != "" {
			idTag = queryTag
		}
		if paramsTag != "" {
			idTag = paramsTag
		}

		message := fmt.Sprintf("Field validation for '%s' failed on the '%s' tag", idTag, err.Tag())

		// get validate tag that causes the error
		switch err.Tag() {
		case "required":

			message = fmt.Sprintf("%s is required.", idTagName)
		case "email":
			message = fmt.Sprintf("%s is not a valid email address.", idTag)
		case "email_blacklist":
			message = fmt.Sprintf("email %v is not allowed.", value)
		case "date":
			message = fmt.Sprintf("%s is not a valid date format (Y-m-d).", idTagName)
		case "min":
			// check if the field is a number or a string
			if _, ok := value.(int); ok {
				message = fmt.Sprintf("%s must be at least %s.", idTagName, err.Param())
			} else {
				message = fmt.Sprintf("%s must be at least %s characters.", idTagName, err.Param())
			}
		case "max":
			// check if the field is a number or a string
			if _, ok := value.(int); ok {
				message = fmt.Sprintf("%s must not be greater than %s.", idTagName, err.Param())
			} else {
				message = fmt.Sprintf("%s must not be greater than %s characters.", idTagName, err.Param())
			}
		case "eqfield":
			eqField := err.Param()
			eqFieldTag, _ := reflect.TypeOf(payload).Elem().FieldByName(eqField)
			eqFieldJSONTag := eqFieldTag.Tag.Get("json")
			message = fmt.Sprintf("%s must be equal to %s.", idTagName, eqFieldJSONTag)
		case "oneof":
			message = fmt.Sprintf("%s must be one of %s.", idTagName, err.Param())
		}

		errorMessages[idTag] = append(errorMessages[idTag], message)
	}

	return code, errorMessages
}
