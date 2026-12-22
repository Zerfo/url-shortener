package link

import (
	"context"
	pb "url-shortener/gen/urlshortener/v1"
)

func (h *Handler) GetByLongURL(ctx context.Context, req *pb.GetByLongURLRequest) (*pb.Link, error) {
	result, err := h.service.GetByLongURL(ctx, req.GetLongUrl())
	if err != nil {
		return nil, toGRPCError(err)
	}

	return toProtoLink(result), nil
}
