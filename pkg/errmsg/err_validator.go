package errmsg

import (
	"fmt"
	"log"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

func errorValidationHandler[T any](err error, payload *T) (int, map[string][]string) {
	var (
		errorMessages = make(map[string][]string)
		code          = 400
	)

	for _, err := range err.(validator.ValidationErrors) {
		var (
			// Get the JSON tag name
			namespace  = err.Namespace()               // ex: UpdateInterestRequest.interest
			fieldParts = strings.Split(namespace, ".") // ex: [UpdateInterestRequest, interest]

			field      string
			fieldInMsg string
			message    string

			value     = err.Value()
			valueType = reflect.TypeOf(value)

			// Get the error message
		)
		lastField := fieldParts[len(fieldParts)-1]                                // get the last element
		fieldParts = fieldParts[1:]                                               // remove the first element
		field = strings.Join(fieldParts, ".")                                     // join the rest of the elements
		if strings.Contains(lastField, "_") && strings.Contains(lastField, "]") { // check if the last element contains "_" and "]", ex: interested_in[0]
			// fieldInMsg = field
			// remove characters between "[" and "]"
			fieldInMsg = strings.ReplaceAll(lastField, "_", " ")
			fieldInMsg = fieldInMsg[:strings.Index(fieldInMsg, "[")] // remove characters after "[" ("interested_in[0]" => "interested_in")
		} else {
			fieldInMsg = strings.ReplaceAll(lastField, "_", " ")
			if strings.Contains(fieldInMsg, "[") {
				fieldInMsg = fieldInMsg[:strings.Index(fieldInMsg, "[")] // remove characters after "[" ("interested_in[0]" => "interested_in")
			}
		}

		if err.Param() != "" {
			message = fmt.Sprintf("field validation for '%s' failed on the '%s' tag with param '%s'", field, err.Tag(), err.Param())
		} else {
			message = fmt.Sprintf("field validation for '%s' failed on the '%s' tag", field, err.Tag())
		}

		// get validate tag that causes the error
		switch err.Tag() {
		case "required":
			message = fmt.Sprintf("%s is required", fieldInMsg)
		case "email":
			message = fmt.Sprintf("%s is not a valid email address", field)
		case "email_blacklist":
			message = fmt.Sprintf("email %v is not allowed", value)
		case "strong_password":
			message = fmt.Sprintf("%s must be at least 8 characters and contain at least one uppercase letter, one lowercase letter, and one number", fieldInMsg)
		case "exist":
			message = "resource is not exist"
		case "datetime":
			message = fmt.Sprintf("%s is not a valid datetime format (Ex: %s)", fieldInMsg, err.Param())
		case "ulid":
			message = fmt.Sprintf("%s is not a valid ULID", fieldInMsg)
		case "min":
			// check if the field is a number or a string
			if valueType.Kind() == reflect.Int || valueType.Kind() == reflect.Int8 || valueType.Kind() == reflect.Int16 || valueType.Kind() == reflect.Int32 || valueType.Kind() == reflect.Int64 || valueType.Kind() == reflect.Float32 || valueType.Kind() == reflect.Float64 {
				message = fmt.Sprintf("%s must be at least %s", fieldInMsg, err.Param())
			}
			if valueType.Kind() == reflect.String {
				message = fmt.Sprintf("%s must be at least %s characters", fieldInMsg, err.Param())
			}
			if valueType.Kind() == reflect.Slice {
				message = fmt.Sprintf("%s must have at least %s items", fieldInMsg, err.Param())
			}
		case "max":
			// check if the field is a number or a string
			if _, ok := value.(int); ok {
				message = fmt.Sprintf("%s must not be greater than %s", fieldInMsg, err.Param())
			}
			if _, ok := value.(float64); ok {
				message = fmt.Sprintf("%s must not be greater than %s", fieldInMsg, err.Param())
			}
			if _, ok := value.(string); ok {
				message = fmt.Sprintf("%s must not be greater than %s characters", fieldInMsg, err.Param())
			}
			if valueType.Kind() == reflect.Slice {
				message = fmt.Sprintf("%s must not have more than %s items", fieldInMsg, err.Param())
			}
		case "gt":
			message = fmt.Sprintf("%s must be greater than %s", fieldInMsg, err.Param())
		case "gte":
			message = fmt.Sprintf("%s must be greater than or equal to %s", fieldInMsg, err.Param())
		case "lt":
			message = fmt.Sprintf("%s must be less than %s", fieldInMsg, err.Param())
		case "lte":
			message = fmt.Sprintf("%s must be less than or equal to %s", fieldInMsg, err.Param())
		case "latitude":
			message = fmt.Sprintf("%s must be a valid latitude", fieldInMsg)
		case "longitude":
			message = fmt.Sprintf("%s must be a valid longitude", fieldInMsg)
		case "numeric":
			message = fmt.Sprintf("%s must be a number", fieldInMsg)
		case "eqfield":
			eqField := err.Param()
			eqFieldName := ""
			eqFieldTag, _ := reflect.TypeOf(payload).Elem().FieldByName(eqField)
			eqFieldJSONTag := eqFieldTag.Tag.Get("json")
			eqFieldQueryTag := eqFieldTag.Tag.Get("query")
			eqFieldFormTag := eqFieldTag.Tag.Get("form")
			eqFieldParamsTag := eqFieldTag.Tag.Get("params")

			if eqFieldJSONTag != "" {
				eqFieldName = strings.ReplaceAll(eqFieldJSONTag, "_", " ")
			}
			if eqFieldQueryTag != "" {
				eqFieldName = strings.ReplaceAll(eqFieldQueryTag, "_", " ")
			}
			if eqFieldFormTag != "" {
				eqFieldName = strings.ReplaceAll(eqFieldFormTag, "_", " ")
			}
			if eqFieldParamsTag != "" {
				eqFieldName = strings.ReplaceAll(eqFieldParamsTag, "_", " ")
			}

			message = fmt.Sprintf("%s must be equal to %s", fieldInMsg, eqFieldName)
		case "required_if":
			requiredIfField := err.Param()
			fieldParts := strings.Split(requiredIfField, " ")
			if len(fieldParts) != 2 {
				log.Printf("invalid required_if tag: %s", requiredIfField)
				continue
			}

			requiredIfField = fieldParts[0]
			requiredIfFieldValue := fieldParts[1]

			requiredIfFieldName := ""
			requiredIfFieldTag, _ := reflect.TypeOf(payload).Elem().FieldByName(requiredIfField)
			requiredIfFieldJSONTag := requiredIfFieldTag.Tag.Get("json")
			requiredIfFieldQueryTag := requiredIfFieldTag.Tag.Get("query")
			requiredIfFieldFormTag := requiredIfFieldTag.Tag.Get("form")
			requiredIfFieldParamsTag := requiredIfFieldTag.Tag.Get("params")

			if requiredIfFieldJSONTag != "" {
				requiredIfFieldName = strings.ReplaceAll(requiredIfFieldJSONTag, "_", " ")
			}
			if requiredIfFieldQueryTag != "" {
				requiredIfFieldName = strings.ReplaceAll(requiredIfFieldQueryTag, "_", " ")
			}
			if requiredIfFieldFormTag != "" {
				requiredIfFieldName = strings.ReplaceAll(requiredIfFieldFormTag, "_", " ")
			}
			if requiredIfFieldParamsTag != "" {
				requiredIfFieldName = strings.ReplaceAll(requiredIfFieldParamsTag, "_", " ")
			}

			message = fmt.Sprintf("%s is required when %s is %s", fieldInMsg, requiredIfFieldName, requiredIfFieldValue)

		case "oneof":
			oneOfValues := strings.Split(err.Param(), " ")
			oneOfValues[len(oneOfValues)-1] = "or " + oneOfValues[len(oneOfValues)-1]
			oneOfValuesStr := strings.Join(oneOfValues, ", ")
			message = fmt.Sprintf("%s must be one of %s", fieldInMsg, oneOfValuesStr)
		case "base64":
			message = fmt.Sprintf("%s must be a valid base64 string", fieldInMsg)
		case "unique_in_slice":
			message = fmt.Sprintf("%s elements must be unique", fieldInMsg)
		case "alphanum":
			message = fmt.Sprintf("%s must contain only letters and numbers", fieldInMsg)
		case "canadian_phone_number":
			message = fmt.Sprintf("%s must be a valid Canadian phone number", fieldInMsg)
		}

		errorMessages[field] = append(errorMessages[field], message)
	}

	return code, errorMessages
}
