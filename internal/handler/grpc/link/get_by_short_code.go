package link

import (
	"context"
	pb "url-shortener/gen/urlshortener/v1"
)

func (h *Handler) GetByShortCode(ctx context.Context, req *pb.GetByShortCodeRequest) (*pb.Link, error) {
	result, err := h.service.GetByShortCode(ctx, req.GetShortCode())
	if err != nil {
		return nil, toGRPCError(err)
	}

	return toProtoLink(result), nil
}
