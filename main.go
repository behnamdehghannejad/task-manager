package main

import (
	"fmt"
	"log"
	"task-manager/internal/config"
	"task-manager/internal/server"
)

func main() {
	// Load configuration
	cfg := loadConfiguration()
	initPostgres(cfg)
	initRedis(cfg)

	runServer(cfg)
}

func runServer(cfg *config.Config) {
	grpcAddress := fmt.Sprintf("%s:%d", cfg.GRPC.Host, cfg.GRPC.Port)
	// Start HTTP Gateway in goroutine
	go server.RunHTTPGateway(grpcAddress, cfg.App.Port)

	// Start gRPC server in main thread (blocking)
	server.RunGrpcServer(cfg, grpcAddress)
}

func loadConfiguration() *config.Config {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	return cfg
}

func initPostgres(cfg *config.Config) {
	if _, err := config.NewPostgres(cfg); err != nil {
		log.Fatal(err)
	}
}

func initRedis(cfg *config.Config) {
	config.NewRedis(cfg)
	log.Println("Redis client running on ", cfg.Redis.Host, ":", cfg.Redis.Port)
}
