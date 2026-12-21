package shortcode_test

import (
	"fmt"
	"strings"
	"testing"
	shortcode "url-shortener/internal/shortcode"
)

const (
	charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	length  = 7
)

func TestGenerateLength(t *testing.T) {
	code := generateCode(t)
	assertLength(t, code)
}

func TestGenerateCharset(t *testing.T) {
	code := generateCode(t)
	assertCharset(t, code)
}

func TestGenerateMultiple(t *testing.T) {
	for i := range 1000 {
		t.Run(fmt.Sprintf("case_%d", i), func(t *testing.T) {
			code := generateCode(t)
			assertLength(t, code)
			assertCharset(t, code)
		})
	}
}

func generateCode(t *testing.T) string {
	t.Helper()

	code, err := shortcode.Generate()

	if err != nil {
		t.Fatalf("Generate() returned unexpected error: %v", err)
	}

	return code
}

func assertLength(t *testing.T, code string) {
	t.Helper()

	if len(code) != length {
		t.Errorf("Generate() length = %d, want %d", len(code), length)
	}
}

func assertCharset(t *testing.T, code string) {
	t.Helper()

	for i, rn := range code {
		if !strings.ContainsRune(charset, rn) {
			t.Errorf("Generate() returned invalid character %q at index %d", rn, i)
		}
	}
}
