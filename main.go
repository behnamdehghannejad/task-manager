package main

import (
	"database/sql"
	"fmt"
	"log"
	"task-manager/internal/config"
	handler2 "task-manager/internal/handler"
	"task-manager/internal/repository"
	"task-manager/internal/server"
	service2 "task-manager/internal/service"
)

func main() {
	// Load configuration
	cfg := loadConfiguration()
	db := initPostgres(cfg)
	initRedis(cfg)

	repo := repository.NewTaskRepository(db)
	service := service2.NewTaskService(repo)
	taskHandler := handler2.NewTaskHandler(service)

	runServer(cfg, taskHandler)
}

func runServer(cfg *config.Config, taskHandler *handler2.TaskHandler) {
	grpcAddress := fmt.Sprintf("%s:%d", cfg.GRPC.Host, cfg.GRPC.Port)
	// Start HTTP Gateway in goroutine
	go server.RunHTTPGateway(grpcAddress, cfg.App.Port)

	// Start gRPC server in main thread (blocking)
	server.RunGrpcServer(cfg, grpcAddress, taskHandler)
}

func loadConfiguration() *config.Config {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	return cfg
}

func initPostgres(cfg *config.Config) *sql.DB {
	postgres, err := config.NewPostgres(cfg)
	if err != nil {
		log.Fatal(err)
	}

	return postgres
}

func initRedis(cfg *config.Config) {
	config.NewRedis(cfg)
	log.Println("Redis client running on ", cfg.Redis.Host, ":", cfg.Redis.Port)
}
