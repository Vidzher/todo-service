package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Vidzher/todo-service/internal/cache"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_http_middleware "github.com/Vidzher/todo-service/internal/core/http"
	core_http_server "github.com/Vidzher/todo-service/internal/core/http/server"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
	auth_handler_http "github.com/Vidzher/todo-service/internal/features/auth/handler/http"
	auth_service "github.com/Vidzher/todo-service/internal/features/auth/service"
	task_handler_http "github.com/Vidzher/todo-service/internal/features/task/handler/http"
	task_repository_json "github.com/Vidzher/todo-service/internal/features/task/repository/json"
	task_service "github.com/Vidzher/todo-service/internal/features/task/service"
	user_handler_http "github.com/Vidzher/todo-service/internal/features/user/handler/http"
	user_repository_json "github.com/Vidzher/todo-service/internal/features/user/repository/json"
	user_service "github.com/Vidzher/todo-service/internal/features/user/service"
	"github.com/go-playground/validator/v10"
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

	validate := validator.New(validator.WithRequiredStructEnabled())

	httpConfig := core_http_server.NewConfigMust()

	JSONStorage := task_repository_json.NewTaskRepository(httpConfig.TasksPath, httpConfig.OpTimeout)
	taskService := task_service.NewTaskService(JSONStorage)
	taskHTTPHandler := task_handler_http.NewTaskHandler(taskService, validate)

	userJSONStorage := user_repository_json.NewUserRepository(httpConfig.UsersPath, httpConfig.OpTimeout)
	userService := user_service.NewUserService(userJSONStorage)
	userHTTPHandler := user_handler_http.NewUserHandler(userService, validate)

	authService := auth_service.NewAuthService(userJSONStorage)
	authHandler := auth_handler_http.NewAuthHandler(authService, validate)

	userCache := cache.NewCache[int, domain_user.User](
		time.Duration(time.Duration(5).Minutes()),
		nil,
	)

	httpServer := core_http_server.NewHTTPServer(
		httpConfig,
		logger,
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Trace(),
	)

	authMiddleware := core_http_middleware.Auth(userCache, userService)

	apiVersionRouter := core_http_server.NewAPIVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouter.RegisterProtectedRoutes(authMiddleware, taskHTTPHandler.Routes()...)
	apiVersionRouter.RegisterProtectedRoutes(authMiddleware, userHTTPHandler.Routes()...)
	apiVersionRouter.RegisterRoutes(authHandler.Routes()...)

	httpServer.RegisterRouters(apiVersionRouter)

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("failed to start HTTP server: %s", zap.Error(err))
	}
}
