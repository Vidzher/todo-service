package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	core_http_middleware "github.com/Vidzher/todo-service/internal/core/http"
	core_http_server "github.com/Vidzher/todo-service/internal/core/http/server"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
	task_handler_http "github.com/Vidzher/todo-service/internal/features/task/handler/http"
	task_repository_json "github.com/Vidzher/todo-service/internal/features/task/repository/json"
	task_service "github.com/Vidzher/todo-service/internal/features/task/service"
	"go.uber.org/zap"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	loggerCfg := core_logger.NewConfigMust()
	logger, err := core_logger.NewLogger(loggerCfg)
	if err != nil {
		fmt.Printf("failed to init logger: %s", err.Error())
		os.Exit(1)
	}
	defer logger.Close()

	httpConfig := core_http_server.NewConfigMust()

	JSONStorage := task_repository_json.NewTaskRepository("tasks.json")
	service := task_service.NewTaskService(JSONStorage)
	tasksHTTPHandler := task_handler_http.NewTaskHandler(service)

	httpServer := core_http_server.NewHTTPServer(
		httpConfig,
		logger,
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Trace(),
	)

	apiVersionRouter := core_http_server.NewAPIVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouter.RegisterRoutes(tasksHTTPHandler.Routes()...)

	httpServer.RegisterRouters(apiVersionRouter)

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("failed to start HTTP server: %s", zap.Error(err))
	}
}
