package handler

import (
	"context"

	pb "task-manager/proto/generate"
)

type TaskHandler struct {
	pb.UnimplementedTaskServiceServer
}

func NewTaskHandler() *TaskHandler {
	return &TaskHandler{}
}

func (h *TaskHandler) CreateTask(ctx context.Context, req *pb.CreateTaskRequest) (*pb.CreateTaskResponse, error) {
	return &pb.CreateTaskResponse{Message: "Task created: " + req.Name}, nil
}
