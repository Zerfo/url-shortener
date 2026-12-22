package link

import (
	"context"
	"errors"
	linkrepo "url-shortener/internal/repository/link"
	linkservice "url-shortener/internal/service/link"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func toGRPCError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")
	case errors.Is(err, linkservice.ErrInvalidURL):
		return status.Error(codes.InvalidArgument, "invalid URL")
	case errors.Is(err, linkservice.ErrInvalidShortCode):
		return status.Error(codes.InvalidArgument, "invalid short code")
	case errors.Is(err, linkrepo.ErrLinkNotFound):
		return status.Error(codes.NotFound, "link not found")
	case errors.Is(err, linkservice.ErrMaxAttemptsExceeded):
		return status.Error(codes.Internal, "failed to generate short code")
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
