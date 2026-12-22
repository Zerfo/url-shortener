package link

import (
	"context"
	pb "url-shortener/gen/urlshortener/v1"
)

func (h *Handler) Create(ctx context.Context, req *pb.CreateRequest) (*pb.Link, error) {
	result, err := h.service.Create(ctx, req.GetLongUrl())
	if err != nil {
		return nil, toGRPCError(err)
	}

	return toProtoLink(result), nil
}
