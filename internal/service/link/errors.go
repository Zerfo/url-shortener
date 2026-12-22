package link

import "errors"

var (
	ErrInvalidURL          = errors.New("invalid URL")
	ErrMaxAttemptsExceeded = errors.New("max attempts exceeded")
)
