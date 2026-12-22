package shortcode

import "strings"

func IsValid(code string) bool {
	if len(code) != length {
		return false
	}

	for _, rn := range code {
		if !strings.ContainsRune(charset, rn) {
			return false
		}
	}

	return true
}
