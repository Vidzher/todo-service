package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Vidzher/todo-service/config"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
	notification_mailer "github.com/Vidzher/todo-service/internal/features/notification/mailer"
	notification_service "github.com/Vidzher/todo-service/internal/features/notification/service"
	task_repository_json "github.com/Vidzher/todo-service/internal/features/task/repository/json"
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

	taskRepository := task_repository_json.NewTaskRepository(cfg.HTTP.TasksPath, cfg.HTTP.OpTimeout, cfg.HTTP.CacheTTL)
	mailer := notification_mailer.NewMailer(cfg.Notifier.WorkersCount)
	service := notification_service.NewNotificationService(taskRepository, mailer, logger)

	service.Run(ctx, cfg.Notifier.Ticker)
}
