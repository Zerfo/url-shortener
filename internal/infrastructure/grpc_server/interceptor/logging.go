package interceptor

import (
	"context"
	"time"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Logging(log zerolog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		result, err := handler(ctx, req)
		duration := time.Since(start)

		code := status.Code(err)

		level := logLevel(code)

		log.
			WithLevel(level).
			Str("method", info.FullMethod).
			Str("code", code.String()).
			Dur("duration_ms", duration).
			Msg("gRPC request completed")

		return result, err
	}
}

func logLevel(code codes.Code) zerolog.Level {
	switch code {
	case
		codes.OK,
		codes.Canceled:
		return zerolog.InfoLevel
	case
		codes.InvalidArgument,
		codes.NotFound,
		codes.AlreadyExists,
		codes.DeadlineExceeded,
		codes.Unauthenticated,
		codes.PermissionDenied,
		codes.ResourceExhausted,
		codes.FailedPrecondition,
		codes.OutOfRange,
		codes.Aborted:
		return zerolog.WarnLevel
	default:
		return zerolog.ErrorLevel
	}
}
