package main

import (
	"context"
	"log"
	"net/http"

	"connectrpc.com/connect"
	"github.com/rs/cors"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	taskv1 "example/gen/task/v1"
	"example/gen/task/v1/taskv1connect"

	connectcors "connectrpc.com/cors"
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
	log.Println("Request headers: ", req.Header())
	res := connect.NewResponse(&taskv1.CreateTaskResponse{TaskId: "12345"})
	res.Header().Set(HeaderApiVersion, HeaderDeployVersion)
	return res, nil
}

func (s *TaskServer) GetTask(
	ctx context.Context,
	req *connect.Request[taskv1.GetTaskRequest],
) (*connect.Response[taskv1.GetTaskResponse], error) {
	log.Println("Request headers: ", req.Header())
	res := connect.NewResponse(&taskv1.GetTaskResponse{TaskId: "12345", Title: "Sample Task", Description: "This is a sample task."})
	res.Header().Set(HeaderApiVersion, HeaderDeployVersion)
	return res, nil
}

func withCORS(h http.Handler) http.Handler {
	middleware := cors.New(cors.Options{
		AllowedOrigins: []string{"http://localhost:3000"},
		AllowedMethods: connectcors.AllowedMethods(),
		AllowedHeaders: connectcors.AllowedHeaders(),
		ExposedHeaders: connectcors.ExposedHeaders(),
	})
	return middleware.Handler(h)
}

func main() {
	task := &TaskServer{}
	mux := http.NewServeMux()
	path, handler := taskv1connect.NewTaskServiceHandler(task)
	mux.Handle(path, withCORS(handler))
	http.ListenAndServe(
		"localhost:8080",
		// Use h2c so we can serve HTTP/2 without TLS.
		h2c.NewHandler(mux, &http2.Server{}),
	)
}
