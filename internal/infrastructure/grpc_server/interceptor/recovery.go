package interceptor

import (
	"context"
	"fmt"
	"runtime/debug"

	"github.com/rs/zerolog"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func Recovery(log zerolog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp any, err error) {

		defer func() {
			rec := recover()
			if rec != nil {
				stack := debug.Stack()

				log.
					Error().
					Str("method", info.FullMethod).
					Str("panic_type", fmt.Sprintf("%T", rec)).
					Str("stack", string(stack)).
					Msg("gRPC panic recovered")

				resp = nil
				err = status.Error(codes.Internal, "internal server error")
			}
		}()

		return handler(ctx, req)
	}
}
