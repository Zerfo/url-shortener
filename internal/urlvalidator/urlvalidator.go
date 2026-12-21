package urlvalidator

import (
	"net/url"
	"strconv"
	"strings"
)

func IsValid(rawURL string) bool {
	if rawURL == "" {
		return false
	}

	if strings.Contains(rawURL, " ") {
		return false
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}

	if u.User != nil {
		return false
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}

	if u.Hostname() == "" {
		return false
	}

	if portStr := u.Port(); portStr != "" {
		port, err := strconv.ParseUint(portStr, 10, 16)
		if err != nil || port < 1 {
			return false
		}
	}

	return true
}
