package pkg

import (
	"strings"

	"github.com/oklog/ulid/v2"
)

func SanitizeFilename(s string, makeUnique bool) (result string) {
	// Trim leading and trailing spaces
	s = strings.TrimSpace(s)

	// Replace spaces with underscores
	result = strings.ReplaceAll(s, " ", "_")

	// Replace other characters with underscores
	invalidChars := []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|", "#", "%", "&", "{", "}", "^", "~", "[", "]", "(", ")", "`"}
	for _, char := range invalidChars {
		result = strings.ReplaceAll(result, char, "_")
	}

	// Make the filename unique
	if makeUnique {
		result = ulid.Make().String() + "_" + result
	}

	return result
}
