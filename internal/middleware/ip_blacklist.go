package middleware

import "github.com/gofiber/fiber/v2"

var blacklist = [...]string{
	"104.152.52.150",
	"104.248.69.66",
	"134.209.63.213",
	"135.125.244.52",
	"147.185.133.155",
	"15.235.41.22",
	"159.89.47.107",
	"159.89.158.196",
	"193.188.22.227",
	"4.151.218.216",
	"45.190.160.59",
	"45.33.95.75",
	"45.79.168.130",
	"45.79.73.208",
	"64.62.197.236",
	"64.62.197.237",
	"67.205.140.148",
	"71.6.134.233",
	"78.153.140.177",

	"8.213.33.170",
	"47.91.125.252",
	"83.97.73.245",
	"48.217.212.213",
	"205.210.31.231",
	"31.13.224.36",
	"52.160.33.133",
	"50.6.173.4",
	"35.203.211.97",
	"92.249.48.232",
	"50.6.194.151",
	"185.224.128.59",
	"179.43.191.19",
	"50.6.194.219",
	"78.153.140.223",
	"50.6.174.157",
	"45.137.201.200",
	"85.192.56.104",
	"35.216.234.27",
	"184.105.247.254",
	"80.94.93.246",
	"193.3.19.220",
}

func IPBlacklist(c *fiber.Ctx) error {
	// Get the client's IP address from the request
	ip := c.Get("X-Real-IP")

	// Check if the IP address is in the blacklist
	if isBlacklisted(ip) {
		// Return a 403 Forbidden response
		return c.SendStatus(fiber.StatusForbidden)
	}

	// Continue to the next handler
	return c.Next()
}

// isBlacklisted checks if the given IP address is in the blacklist
func isBlacklisted(ip string) bool {
	for _, b := range blacklist {
		if b == ip {
			return true
		}
	}
	return false
}
