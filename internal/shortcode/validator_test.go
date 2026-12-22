package shortcode_test

import (
	"testing"
	"url-shortener/internal/shortcode"
)

func TestIsValid(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"valid_mixed", "aB3dE12", true},
		{"valid_digits", "1234567", true},
		{"valid_uppercase", "ABCDEFG", true},
		{"valid_lowercase", "abcdefg", true},
		{"empty", "", false},
		{"too_short", "abc123", false},
		{"too_long", "abc12345", false},
		{"special_character", "abc_123", false},
		{"whitespace", "abc 123", false},
		{"unicode", "я12345", false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := shortcode.IsValid(test.input)

			if result != test.want {
				t.Errorf("IsValid(%q) = %v, want %v", test.input, result, test.want)
			}
		})
	}
}
