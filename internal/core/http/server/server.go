package core_http_server

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/Vidzher/todo-service/config"
	core_http_middleware "github.com/Vidzher/todo-service/internal/core/http"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
	"go.uber.org/zap"
)

type HTTPServer struct {
	mux        *http.ServeMux
	config     config.Config
	logger     *core_logger.Logger
	middleware []core_http_middleware.Middleware
}

func NewHTTPServer(
	cfg config.Config,
	logger *core_logger.Logger,
	middleware ...core_http_middleware.Middleware,
) *HTTPServer {
	return &HTTPServer{
		mux:        http.NewServeMux(),
		config:     cfg,
		logger:     logger,
		middleware: middleware,
	}
}

func (s *HTTPServer) Run(ctx context.Context) error {
	var handler http.Handler = s.mux
	for i := len(s.middleware) - 1; i >= 0; i-- {
		handler = s.middleware[i](handler)
	}

	server := &http.Server{
		Addr:    s.config.HTTP.Address,
		Handler: handler,
	}

	ch := make(chan error, 1)

	go func() {
		defer close(ch)

		s.logger.Info("start HTTP server on", zap.String("address", s.config.HTTP.Address))

		if err := server.ListenAndServe(); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				ch <- err
			}
		}
	}()

	select {
	case err := <-ch:
		if err != nil {
			return fmt.Errorf("listen and serve HTTP: %w", err)
		}

	case <-ctx.Done():
		s.logger.Warn("shutdown HTTP server")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.config.HTTP.ShutdownTimeout)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shutdown HTTP server: %w", err)
		}

		s.logger.Warn("HTTP server stopper")
	}

	return nil
}

func (s *HTTPServer) RegisterRouters(routers ...*APIVersionRouter) {
	for _, router := range routers {
		prefix := "/api/" + string(router.apiVersion)
		s.mux.Handle(
			prefix+"/",
			http.StripPrefix(prefix, router),
		)
	}
}
