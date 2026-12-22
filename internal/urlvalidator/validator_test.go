package urlvalidator_test

import (
	"testing"
	urlvalidator "url-shortener/internal/urlvalidator"
)

func TestIsValid(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{"valid_https", "https://google.com", true},
		{"valid_http", "http://google.com", true},
		{"localhost_with_port", "http://localhost:8080", true},
		{"ipv4", "http://127.0.0.1:8080", true},
		{"ipv6", "http://[::1]:8080", true},
		{"query_params", "https://example.com?q=hello", true},
		{"fragment", "https://example.com/path#section", true},
		{"empty_string", "", false},
		{"missing_scheme", "google.com", false},
		{"missing_host", "https://", false},
		{"port_without_host", "https://:8080", false},
		{"invalid_scheme", "ftp://example.com", false},
		{"javascript_scheme", "javascript:alert(1)", false},
		{"invalid_port", "https://example.com:abc", false},

		{"port_out_of_range", "https://example.com:99999", false},
		{"port_zero", "https://example.com:0", false},
		{"port_max", "https://example.com:65535", true},

		{"path_with_spaces", "https://example.com/path with spaces", false},
		{"encoded_path", "https://example.com/path%20with%20spaces", true},
		{"query_with_spaces", "https://example.com?name=John Doe", false},
		{"encoded_query", "https://example.com?name=John%20Doe", true},
		{"invalid_escape", "https://example.com/%zz", false},

		{"credentials", "https://user:password@example.com", false},

		{"unicode_domain", "https://пример.рф", true},
		{"uppercase_scheme", "HTTPS://EXAMPLE.COM", true},
		{"protocol_relative", "//example.com", false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := urlvalidator.IsValid(test.input)

			if result != test.want {
				t.Errorf("IsValid(%q) = %v, want %v", test.input, result, test.want)
			}
		})
	}
}
