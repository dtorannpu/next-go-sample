package main

import (
	"example/internal/infrastructure/db/gorm/entity"
	"example/internal/infrastructure/db/gorm/repository"
	"example/internal/service"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/hlog"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"example/internal/interfaces/handler"

	"example/internal/infrastructure/db/gorm"

	"github.com/justinas/alice"
)

func main() {
	host, err := os.Hostname()
	if err != nil {
		log.Fatal("Failed to get hostname:", err)
	}

	logger := zerolog.New(os.Stdout).With().
		Timestamp().
		Str("role", "task-server").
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

	allowedOrigins := os.Getenv("ALLOWED_ORIGINS")
	if allowedOrigins != "" {
		origins := strings.Split(allowedOrigins, ",")
		for i := range origins {
			origins[i] = strings.TrimSpace(origins[i])
		}
		c = c.Append(handler.Cors(origins))
	}

	dsn := os.Getenv("DATABASE_DSN")
	gormDB := gorm.NewGormDB(dsn)
	err = gormDB.AutoMigrate(&entity.Task{})
	if err != nil {
		log.Fatal("Failed to db migration")
		return
	}
	taskRepository := repository.NewTaskRepository(gormDB)
	taskService := service.NewTaskService(taskRepository)
	path, taskHandler := handler.NewTaskHandler(taskService)
	taskHandler = c.Then(taskHandler)
	mux := http.NewServeMux()
	mux.Handle(path, taskHandler)

	if err := http.ListenAndServe(
		"localhost:8080",
		// Use h2c so we can serve HTTP/2 without TLS.
		h2c.NewHandler(mux, &http2.Server{}),
	); err != nil {
		logger.Fatal().Err(err).Msg("Startup failed")
	}
}
