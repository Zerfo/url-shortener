package app

import (
	pb "url-shortener/gen/urlshortener/v1"
	linkGRPCHandler "url-shortener/internal/handler/grpc/link"
	linkservice "url-shortener/internal/service/link"

	"google.golang.org/grpc"
)

func registerGRPCHandlers(server grpc.ServiceRegistrar, service *linkservice.Service) {
	handler := linkGRPCHandler.New(service)

	pb.RegisterURLShortenerServer(server, handler)
}
