package service

import (
	"context"
	taskv1 "example/gen/task/v1"

	"connectrpc.com/connect"
)

type TaskServer struct{}

const (
	HeaderApiVersion    = "x-task-api-version"
	HeaderDeployVersion = "v1"
)

func (s *TaskServer) CreateTask(
	ctx context.Context,
	req *connect.Request[taskv1.CreateTaskRequest],
) (*connect.Response[taskv1.CreateTaskResponse], error) {
	res := connect.NewResponse(&taskv1.CreateTaskResponse{TaskId: "12345"})
	res.Header().Set(HeaderApiVersion, HeaderDeployVersion)
	return res, nil
}

func (s *TaskServer) GetTask(
	ctx context.Context,
	req *connect.Request[taskv1.GetTaskRequest],
) (*connect.Response[taskv1.GetTaskResponse], error) {
	res := connect.NewResponse(&taskv1.GetTaskResponse{TaskId: "12345", Title: "Sample Task", Description: "This is a sample task."})
	res.Header().Set(HeaderApiVersion, HeaderDeployVersion)
	return res, nil
}
