package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	core_http_server "github.com/Vidzher/todo-service/internal/core/http/server"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	httpConfig := core_http_server.NewConfigMust()

	httpServer := core_http_server.NewHTTPServer(httpConfig)
	if err := httpServer.Run(ctx); err != nil {
		log.Fatalf("failed to start HTTP server: %s", err.Error())
	}
}
