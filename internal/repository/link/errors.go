package link

import "errors"

var (
	ErrLinkNotFound           = errors.New("link not found")
	ErrShortCodeAlreadyExists = errors.New("short code already exists")
	ErrLongURLAlreadyExists   = errors.New("long URL already exists")
)
