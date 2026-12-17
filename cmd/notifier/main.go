package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	core_http_server "github.com/Vidzher/todo-service/internal/core/http/server"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
	notification_mailer "github.com/Vidzher/todo-service/internal/features/notification/mailer"
	notification_service "github.com/Vidzher/todo-service/internal/features/notification/service"
	task_repository_json "github.com/Vidzher/todo-service/internal/features/task/repository/json"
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

	taskRepository := task_repository_json.NewTaskRepository(httpConfig.TasksPath, httpConfig.OpTimeout)
	// TODO: fetch workers count from config
	mailer := notification_mailer.NewMailer(5)
	service := notification_service.NewNotificationService(taskRepository, mailer, logger)

	if err := service.Run(ctx); err != nil {
		logger.Error("failed to fetch tasks: %s", zap.Error(err))
	}
}
