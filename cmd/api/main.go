package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Vidzher/todo-service/config"
	"github.com/Vidzher/todo-service/internal/cache"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_http_middleware "github.com/Vidzher/todo-service/internal/core/http"
	core_http_server "github.com/Vidzher/todo-service/internal/core/http/server"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
	auth_handler_http "github.com/Vidzher/todo-service/internal/features/auth/handler/http"
	auth_service "github.com/Vidzher/todo-service/internal/features/auth/service"
	notification_mailer "github.com/Vidzher/todo-service/internal/features/notification/mailer"
	notification_service "github.com/Vidzher/todo-service/internal/features/notification/service"
	task_handler_http "github.com/Vidzher/todo-service/internal/features/task/handler/http"
	task_importer "github.com/Vidzher/todo-service/internal/features/task/importer"
	task_repository_json "github.com/Vidzher/todo-service/internal/features/task/repository/json"
	task_service "github.com/Vidzher/todo-service/internal/features/task/service"
	user_handler_http "github.com/Vidzher/todo-service/internal/features/user/handler/http"
	user_repository_json "github.com/Vidzher/todo-service/internal/features/user/repository/json"
	user_service "github.com/Vidzher/todo-service/internal/features/user/service"
	"github.com/Vidzher/todo-service/internal/profiling"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	cfg := config.NewConfigMust()

	logger, err := core_logger.NewLogger(cfg)
	if err != nil {
		fmt.Printf("failed to init logger: %s", err.Error())
		os.Exit(1)
	}
	defer logger.Close()

	validate := validator.New(validator.WithRequiredStructEnabled())

	tasksImporter := task_importer.NewTaskImporter(cfg.Importer.Limit, cfg.HTTP.OpTimeout)

	JSONStorage := task_repository_json.NewTaskRepository(
		cfg.HTTP.TasksPath,
		cfg.HTTP.OpTimeout,
		cfg.HTTP.CacheTTL,
	)
	taskService := task_service.NewTaskService(JSONStorage, tasksImporter)
	taskHTTPHandler := task_handler_http.NewTaskHandler(taskService, validate)

	userJSONStorage := user_repository_json.NewUserRepository(cfg.HTTP.UsersPath, cfg.HTTP.OpTimeout)
	userService := user_service.NewUserService(userJSONStorage)
	userHTTPHandler := user_handler_http.NewUserHandler(userService, validate)

	authService := auth_service.NewAuthService(userJSONStorage)
	authHandler := auth_handler_http.NewAuthHandler(authService, validate)

	mailer := notification_mailer.NewMailer(cfg.Notifier.WorkersCount)
	notificationService := notification_service.NewNotificationService(JSONStorage, mailer, logger)
	_ = notificationService

	userCache := cache.NewCache[domain_user.UserID, domain_user.User](
		cfg.HTTP.CacheTTL,
		nil,
	)

	httpServer := core_http_server.NewHTTPServer(
		cfg,
		logger,
		core_http_middleware.RequestID(),
		core_http_middleware.Logger(logger),
		core_http_middleware.Recover(),
		core_http_middleware.CORS(),
		core_http_middleware.Trace(),
	)

	authMiddleware := core_http_middleware.Auth(userCache, userService)

	apiVersionRouter := core_http_server.NewAPIVersionRouter(core_http_server.ApiVersion1)
	apiVersionRouter.RegisterProtectedRoutes(authMiddleware, taskHTTPHandler.Routes()...)
	apiVersionRouter.RegisterProtectedRoutes(authMiddleware, userHTTPHandler.Routes()...)
	apiVersionRouter.RegisterRoutes(authHandler.Routes()...)

	httpServer.RegisterRouters(apiVersionRouter)

	profilerServer := profiling.NewProfilingServer(cfg)

	go func() {
		if err := profilerServer.Run(ctx); err != nil {
			logger.Error("failed to start profiling server: %s", zap.Error(err))
		}
	}()

	if err := httpServer.Run(ctx); err != nil {
		logger.Error("failed to start HTTP server: %s", zap.Error(err))
	}
}
