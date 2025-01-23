package pkg

import "regexp"

func IsCanadianPhoneNumber(phone string) bool {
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

func IsIndonesianPhoneNumber(phone string) bool {
	// Regex for Indonesian phone number
	regex := regexp.MustCompile(`^\+62\d{9,15}$`)
	return regex.MatchString(phone)
}
