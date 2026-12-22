package link

import (
	"context"
	"errors"
	"testing"
	"time"
	pb "url-shortener/gen/urlshortener/v1"
	"url-shortener/internal/model"
	linkservice "url-shortener/internal/service/link"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestCreateSuccess(t *testing.T) {
	createdAt := time.Date(2025, 1, 2, 12, 0, 0, 123456789, time.UTC)
	request := &pb.CreateRequest{LongUrl: "https://example.com/Product?id=42"}
	serviceLink := &model.Link{
		ID:        42,
		LongURL:   "https://example.com/Product?id=42",
		ShortCode: "aB3dE12",
		CreatedAt: createdAt,
	}
	expectedLink := &pb.Link{
		Id:        42,
		LongUrl:   "https://example.com/Product?id=42",
		ShortCode: "aB3dE12",
		CreatedAt: timestamppb.New(createdAt),
	}

	mock := &mockService{}
	mock.createFunc = func(_ context.Context, input string) (*model.Link, error) {
		if input != request.LongUrl {
			t.Fatalf("service received %q, want %q", input, request.LongUrl)
		}
		return serviceLink, nil
	}

	result, err := New(mock).Create(t.Context(), request)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if !proto.Equal(result, expectedLink) {
		t.Errorf("Create = %v, want %v", result, expectedLink)
	}
}

func TestCreateErrors(t *testing.T) {
	tests := []struct {
		name string
		req  *pb.CreateRequest
		err  error
		code codes.Code
	}{
		{"invalid_input", &pb.CreateRequest{LongUrl: "bad"}, linkservice.ErrInvalidURL, codes.InvalidArgument},
		{"nil_request", nil, linkservice.ErrInvalidURL, codes.InvalidArgument},
		{"max_attempts", &pb.CreateRequest{LongUrl: "https://example.com"}, linkservice.ErrMaxAttemptsExceeded, codes.Internal},
		{"internal", &pb.CreateRequest{LongUrl: "https://example.com/Product?id=42"}, errors.New("database failure"), codes.Internal},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mock := &mockService{}
			mock.createFunc = func(_ context.Context, input string) (*model.Link, error) {
				if input != test.req.GetLongUrl() {
					t.Fatalf("unexpected service input %q", input)
				}
				return nil, test.err
			}

			result, err := New(mock).Create(t.Context(), test.req)
			if result != nil || status.Code(err) != test.code {
				t.Errorf("Create = (%v, %v), want (nil, %v)", result, err, test.code)
			}
		})
	}
}

func TestCreateContext(t *testing.T) {
	testRequestContext(t, func(ctx context.Context, service *mockService) (*pb.Link, error) {
		return New(service).Create(ctx, &pb.CreateRequest{LongUrl: "https://example.com/Product?id=42"})
	})
}
