package adapter

import (
	"github.com/microcosm-cc/bluemonday"
)

func WithHTMLSanitizer() Option {
	return func(a *Adapter) {
		a.HTMLSanitizer = bluemonday.UGCPolicy()
	}
}
