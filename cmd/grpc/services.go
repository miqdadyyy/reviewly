package main

import (
	"google.golang.org/grpc"

	api "github.com/Aincrads/go-project-template/api/grpc"
)

func InitializeServices(server *grpc.Server) {
	handler := InitHandler()

	server.RegisterService(&api.ExampleService_ServiceDesc, handler)
}
