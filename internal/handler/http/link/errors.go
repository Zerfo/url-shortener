package link

import (
	"context"
	"errors"
	"net/http"
	linkrepo "url-shortener/internal/repository/link"
	linkservice "url-shortener/internal/service/link"
)

func toHTTPStatus(err error) int {
	switch {
	case
		errors.Is(err, linkservice.ErrInvalidShortCode),
		errors.Is(err, linkservice.ErrInvalidURL):
		return http.StatusBadRequest
	case errors.Is(err, linkrepo.ErrLinkNotFound):
		return http.StatusNotFound
	case errors.Is(err, context.DeadlineExceeded):
		return http.StatusServiceUnavailable
	default:
		return http.StatusInternalServerError
	}
}

func toErrorResponse(err error) ErrorResponse {
	switch {
	case errors.Is(err, linkservice.ErrInvalidURL):
		return ErrorResponse{
			Error: "invalid URL",
		}
	case errors.Is(err, linkservice.ErrInvalidShortCode):
		return ErrorResponse{
			Error: "invalid short code",
		}
	case errors.Is(err, linkrepo.ErrLinkNotFound):
		return ErrorResponse{
			Error: "link not found",
		}
	case errors.Is(err, context.DeadlineExceeded):
		return ErrorResponse{
			Error: "service unavailable",
		}
	default:
		return ErrorResponse{
			Error: "internal server error",
		}
	}
}
