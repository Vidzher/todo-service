package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	core_http_server "github.com/Vidzher/todo-service/internal/core/http/server"
	task_handler_http "github.com/Vidzher/todo-service/internal/features/task/handler/http"
	task_repository_json "github.com/Vidzher/todo-service/internal/features/task/repository/json"
	task_service "github.com/Vidzher/todo-service/internal/features/task/service"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	httpConfig := core_http_server.NewConfigMust()

	JSONStorage := task_repository_json.NewTaskRepository("tasks.json")
	service := task_service.NewTaskService(JSONStorage)
	tasksHTTPHandler := task_handler_http.NewTaskHandler(service)

	httpServer := core_http_server.NewHTTPServer(httpConfig)

	apiVersionRouter := core_http_server.NewAPIVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouter.RegisterRoutes(tasksHTTPHandler.Routes()...)

	httpServer.RegisterRouters(apiVersionRouter)

	if err := httpServer.Run(ctx); err != nil {
		log.Fatalf("failed to start HTTP server: %s", err.Error())
	}
}
