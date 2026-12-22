package app

import (
	pb "url-shortener/gen/urlshortener/v1"
	linkhandler "url-shortener/internal/handler/grpc/link"
	"url-shortener/internal/infrastructure/postgres"
	linkrepo "url-shortener/internal/repository/link"
	linkservice "url-shortener/internal/service/link"

	"google.golang.org/grpc"
)

func registerGRPCHandlers(r grpc.ServiceRegistrar) {
	repo := linkrepo.New(postgres.MasterPool, postgres.SlavePool)
	service := linkservice.New(repo)
	handler := linkhandler.New(service)

	pb.RegisterURLShortenerServer(r, handler)
}
