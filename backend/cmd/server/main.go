package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"connectrpc.com/connect"
	"github.com/rs/cors"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/hlog"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	taskv1 "example/gen/task/v1"
	"example/gen/task/v1/taskv1connect"

	"github.com/justinas/alice"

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
	host, err := os.Hostname()
	if err != nil {
		log.Fatal("Failed to get hostname:", err)
	}

	logger := zerolog.New(os.Stdout).With().
		Timestamp().
		Str("role", "task-service").
		Str("host", host).
		Logger()

	c := alice.New()

	c = c.Append(hlog.NewHandler(logger))
	c = c.Append(hlog.AccessHandler(func(r *http.Request, status, size int, duration time.Duration) {
		hlog.FromRequest(r).Info().
			Str("method", r.Method).
			Stringer("url", r.URL).
			Int("status", status).
			Int("size", size).
			Dur("duration", duration).
			Msg("")
	}))
	c = c.Append(hlog.RemoteAddrHandler("ip"))
	c = c.Append(hlog.UserAgentHandler("user_agent"))
	c = c.Append(hlog.RefererHandler("referer"))
	c = c.Append(hlog.RequestIDHandler("req_id", "Request-Id"))

	c = c.Append(withCORS)

	task := &TaskServer{}
	mux := http.NewServeMux()
	path, handler := taskv1connect.NewTaskServiceHandler(task)
	handler = c.Then(handler)
	mux.Handle(path, handler)

	if err := http.ListenAndServe(
		"localhost:8080",
		// Use h2c so we can serve HTTP/2 without TLS.
		h2c.NewHandler(mux, &http2.Server{}),
	); err != nil {
		logger.Fatal().Err(err).Msg("Startup failed")
	}
}
