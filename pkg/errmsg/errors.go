package errmsg

import (
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/lib/pq"
)

var (
	ErrBadRequest     = errors.New("bad request")           // http code 400
	ErrUnauthorized   = errors.New("unauthorized")          // http code 401
	ErrForbidden      = errors.New("forbidden")             // http code 403
	ErrConflict       = errors.New("conflict")              // http code 409
	ErrNotFound       = errors.New("not found")             // http code 404
	ErrInternalServer = errors.New("internal server error") // http code 500
)

func Errors[T comparable](err error, payloads ...*T) (code int, errors map[string][]string) {
	var payload *T
	errors = make(map[string][]string)
	code = 500

	if len(payloads) > 0 {
		payload = payloads[0]
	}

	// REQUEST VALIDATION ERRORS
	if payload != nil {
		if errValidator, ok := err.(validator.ValidationErrors); ok {
			code, errors = errorValidationHandler(errValidator, payload)
		}
	}

	// DATABASE ERRORS
	if errPq, ok := err.(*pq.Error); ok {
		code, errors = errorPqHandler(errPq)
	}

	// CUSTOM ERRORS
	if errHttp, ok := err.(*HttpError); ok {
		code, errors = errorCustomHandler(errHttp)
	}

	return code, errors
}
