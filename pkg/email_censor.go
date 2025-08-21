package pkg

import (
	"regexp"
	"strings"
)

// CensorEmail masks an email but keeps the first and last letter of both the username and the domain
func CensorEmail(text string) string {
	// Define email regex pattern
	emailRegex := `([a-zA-Z0-9._%+-]+)@([a-zA-Z0-9.-]+)\.([a-zA-Z]{2,})`
	re := regexp.MustCompile(emailRegex)

	// Replace email with censored version
	return re.ReplaceAllStringFunc(text, func(email string) string {
		parts := strings.Split(email, "@")
		if len(parts) != 2 {
			return email // Return as-is if something goes wrong
		}

		username := parts[0]
		domainParts := strings.Split(parts[1], ".")
		if len(domainParts) < 2 {
			return email // Return as-is if the domain is malformed
		}

		domain := domainParts[0]               // Extract the main domain (before TLD)
		tld := domainParts[len(domainParts)-1] // Extract the TLD (e.g., com, org)

		// Mask username
		maskedUsername := maskString(username)

		// Mask domain
		maskedDomain := maskString(domain)

		// Return formatted email with TLD intact
		return maskedUsername + "@" + maskedDomain + "." + tld
	})
}

// maskString keeps the first and last character, replacing the middle with asterisks
func maskString(s string) string {
	if len(s) <= 2 {
		return s // Return as-is if too short
	}
	return string(s[0]) + strings.Repeat("*", len(s)-2) + string(s[len(s)-1])
}
