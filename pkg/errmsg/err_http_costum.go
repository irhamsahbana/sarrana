package errmsg

import (
	"fmt"
	"regexp"
)

type HttpError struct {
	Code  int
	Field string
	Msg   string
}

func (e *HttpError) Error() string {
	return fmt.Sprintf("x-[%s][%s]", e.Field, e.Msg)
}

func NewHttpErrors(errCode int, field, msg string) error {
	return &HttpError{
		Code:  errCode,
		Field: field,
		Msg:   msg,
	}
}

func errorCustomHandler(err *HttpError) (int, map[string][]string) {
	var (
		errors = make(map[string][]string)
	)

	// Define the pattern using regular expression
	pattern := `x-\[(.*)\]\[(.*)\]` // x-[field][message]

	// Compile the regular expression
	regex := regexp.MustCompile(pattern)

	// Find the submatch
	matches := regex.FindStringSubmatch(err.Error())

	if len(matches) >= 3 {
		errors[matches[1]] = append(errors[matches[1]], matches[2])
	}

	return err.Code, errors
}
