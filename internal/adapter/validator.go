package adapter

import "codebase-app/pkg/validator"

func WithValidator(v *validator.Validator) Option {
	return func(a *Adapter) {
		a.Validator = v
	}
}
