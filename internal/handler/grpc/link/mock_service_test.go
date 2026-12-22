package link

import (
	"context"
	"testing"
	"time"
	pb "url-shortener/gen/urlshortener/v1"
	"url-shortener/internal/model"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type mockService struct {
	createFunc         func(ctx context.Context, longURL string) (*model.Link, error)
	getByLongURLFunc   func(ctx context.Context, longURL string) (*model.Link, error)
	getByShortCodeFunc func(ctx context.Context, shortCode string) (*model.Link, error)
}

var _ Service = (*mockService)(nil)

func (m *mockService) Create(ctx context.Context, longURL string) (*model.Link, error) {
	if m.createFunc == nil {
		panic("unexpected call to Create")
	}

	return m.createFunc(ctx, longURL)
}

func (m *mockService) GetByLongURL(ctx context.Context, longURL string) (*model.Link, error) {
	if m.getByLongURLFunc == nil {
		panic("unexpected call to GetByLongURL")
	}

	return m.getByLongURLFunc(ctx, longURL)
}

func (m *mockService) GetByShortCode(ctx context.Context, shortCode string) (*model.Link, error) {
	if m.getByShortCodeFunc == nil {
		panic("unexpected call to GetByShortCode")
	}

	return m.getByShortCodeFunc(ctx, shortCode)
}

func testRequestContext(t *testing.T, call func(context.Context, *mockService) (*pb.Link, error)) {
	t.Helper()
	for _, code := range []codes.Code{codes.Canceled, codes.DeadlineExceeded} {
		t.Run(code.String(), func(t *testing.T) {
			var ctx context.Context
			var cancel context.CancelFunc
			if code == codes.Canceled {
				ctx, cancel = context.WithCancel(t.Context())
				cancel()
			} else {
				ctx, cancel = context.WithDeadline(t.Context(), time.Unix(0, 0))
				defer cancel()
			}

			checkContext := func(received context.Context, _ string) (*model.Link, error) {
				return nil, received.Err()
			}
			mock := &mockService{
				createFunc:         checkContext,
				getByLongURLFunc:   checkContext,
				getByShortCodeFunc: checkContext,
			}
			result, err := call(ctx, mock)
			if result != nil || status.Code(err) != code {
				t.Errorf("got (%v, %v), want (nil, %v)", result, err, code)
			}
		})
	}
}
