package server

import (
	"log"
	"net"
	"task-manager/internal/config"
	"task-manager/internal/handler"

	pb "task-manager/proto/generate"

	"google.golang.org/grpc"
)

type Services struct {
	User pb.UserServiceServer
	Task pb.TaskServiceServer
}

func RunGrpcServer(cfg *config.Config, grpcAddress string) {
	taskHandler := handler.NewTaskHandler()
	userHandler := handler.NewUserHandler()

	lis, err := net.Listen("tcp", grpcAddress)
	if err != nil {
		log.Fatal("failed to listen:", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterTaskServiceServer(grpcServer, taskHandler)
	pb.RegisterUserServiceServer(grpcServer, userHandler)

	log.Println("gRPC server running on", grpcAddress)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
