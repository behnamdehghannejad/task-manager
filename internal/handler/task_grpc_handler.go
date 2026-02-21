package handler

import (
	"context"
	"task-manager/internal/dto"

	"task-manager/internal/service"
	pb "task-manager/proto/generate"

	"google.golang.org/protobuf/types/known/emptypb"
)

type TaskHandler struct {
	pb.UnimplementedTaskServiceServer
	taskService service.TaskService
}

func NewTaskHandler(taskService service.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

func (t *TaskHandler) CreateTask(
	ctx context.Context,
	request *pb.CreateTaskRequest,
) (*emptypb.Empty, error) {

	requestDto := dto.CreateTaskRequestDto{
		UserID:      request.UserId,
		Title:       request.Title,
		Description: request.Description,
		Status:      request.Status,
	}

	err := t.taskService.CreateTask(ctx, requestDto)
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (t *TaskHandler) UpdateTaskStatus(
	ctx context.Context,
	request *pb.UpdateTaskStatusRequest,
) (*emptypb.Empty, error) {

	//err := t.taskService.UpdateStatus(ctx, request.TaskId, request.Status)
	//if err != nil {
	//	return nil, err
	//}
	//
	//return &emptypb.Empty{}, nil

	//TODO implement me
	panic("implement me")
}

func (t *TaskHandler) ViewTasks(
	ctx context.Context,
	request *pb.ViewTasksRequest,
) (*pb.ViewTasksResponse, error) {
	//
	//tasks, err := t.taskService.ViewTasks(ctx, request.UserId)
	//if err != nil {
	//	return nil, err
	//}
	//
	//return &pb.ViewTasksResponse{Tasks: tasks}, nil

	//TODO implement me
	panic("implement me")
}
