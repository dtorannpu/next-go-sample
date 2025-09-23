package handler

import (
	"context"
	"errors"
	taskv1 "example/gen/task/v1"
	"example/gen/task/v1/taskv1connect"
	"example/internal/domain"
	"example/internal/domain/model"
	"example/internal/service"
	"net/http"

	"connectrpc.com/connect"
)

type taskServer struct {
	taskService *service.TaskService
}

const (
	HeaderApiVersion    = "x-task-api-version"
	HeaderDeployVersion = "v1"
)

func NewTaskHandler(taskService *service.TaskService) (string, http.Handler) {
	task := &taskServer{
		taskService: taskService,
	}
	return taskv1connect.NewTaskServiceHandler(task)
}

func (s *taskServer) CreateTask(
	ctx context.Context,
	req *connect.Request[taskv1.CreateTaskRequest],
) (*connect.Response[taskv1.CreateTaskResponse], error) {
	t := model.Task{Title: req.Msg.Title, Description: req.Msg.Description}
	task, err := s.taskService.Create(&t)
	if err != nil {
		return nil, connect.NewError(connect.CodeUnknown, err)
	}
	res := connect.NewResponse(&taskv1.CreateTaskResponse{TaskId: task.ID})
	res.Header().Set(HeaderApiVersion, HeaderDeployVersion)
	return res, nil
}

func (s *taskServer) GetTask(
	ctx context.Context,
	req *connect.Request[taskv1.GetTaskRequest],
) (*connect.Response[taskv1.GetTaskResponse], error) {
	task, err := s.taskService.FindByID(req.Msg.TaskId)
	if err != nil {
		if errors.Is(err, domain.ErrTaskNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, err)
		}
		return nil, connect.NewError(connect.CodeUnknown, err)
	}
	res := connect.NewResponse(&taskv1.GetTaskResponse{TaskId: task.ID, Title: task.Title, Description: task.Description})
	res.Header().Set(HeaderApiVersion, HeaderDeployVersion)
	return res, nil
}

func (s *taskServer) ListTasks(
	ctx context.Context,
	req *connect.Request[taskv1.ListTasksRequest],
) (*connect.Response[taskv1.ListTasksResponse], error) {
	tasks, err := s.taskService.List()
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	resTasks := make([]*taskv1.GetTaskResponse, len(tasks))
	for i, t := range tasks {
		resTasks[i] = &taskv1.GetTaskResponse{TaskId: t.ID, Title: t.Title, Description: t.Description}
	}
	res := connect.NewResponse(&taskv1.ListTasksResponse{Tasks: resTasks})
	res.Header().Set(HeaderApiVersion, HeaderDeployVersion)
	return res, nil
}

func (s *taskServer) DeleteTask(
	ctx context.Context,
	req *connect.Request[taskv1.DeleteTaskRequest],
) (*connect.Response[taskv1.DeleteTaskResponse], error) {
	err := s.taskService.Delete(req.Msg.TaskId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	res := connect.NewResponse(&taskv1.DeleteTaskResponse{})
	res.Header().Set(HeaderApiVersion, HeaderDeployVersion)
	return res, nil
}
