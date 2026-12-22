package link

import (
	pb "url-shortener/gen/urlshortener/v1"
	"url-shortener/internal/model"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func toProtoLink(link *model.Link) *pb.Link {
	if link == nil {
		return nil
	}

	return &pb.Link{
		Id:        link.ID,
		ShortCode: link.ShortCode,
		LongUrl:   link.LongURL,
		CreatedAt: timestamppb.New(link.CreatedAt),
	}
}
