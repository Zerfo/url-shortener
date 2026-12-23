package app

import (
	"net/http"
	pb "url-shortener/gen/urlshortener/v1"
	linkGRPCHandler "url-shortener/internal/handler/grpc/link"
	linkHTTPHandler "url-shortener/internal/handler/http/link"
	linkservice "url-shortener/internal/service/link"

	"google.golang.org/grpc"
)

func registerGRPCHandlers(server grpc.ServiceRegistrar, service *linkservice.Service) {
	handler := linkGRPCHandler.New(service)

	pb.RegisterURLShortenerServer(server, handler)
}

func registerHTTPHandlers(mux *http.ServeMux, service *linkservice.Service) {
	handler := linkHTTPHandler.New(service)

	mux.HandleFunc("GET /{code}", handler.Redirect)
}
