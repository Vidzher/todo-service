package profiling

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/pprof"

	"github.com/Vidzher/todo-service/config"
)

type ProfilingServer struct {
	mux *http.ServeMux
	cfg config.Config
}

func NewProfilingServer(cfg config.Config) *ProfilingServer {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.Handle("/debug/pprof/heap", pprof.Handler("heap"))

	return &ProfilingServer{mux: mux, cfg: cfg}
}

func (s *ProfilingServer) Run(ctx context.Context) error {
	server := &http.Server{
		Addr:    s.cfg.HTTP.ProfilerAddr,
		Handler: s.mux,
	}

	ch := make(chan error, 1)

	go func() {
		defer close(ch)

		if err := server.ListenAndServe(); err != nil {
			if errors.Is(err, http.ErrServerClosed) {
				ch <- err
			}
		}
	}()

	select {
	case err := <-ch:
		if err != nil {
			return fmt.Errorf("listen and serve profiling: %w", err)
		}

	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.cfg.HTTP.ShutdownTimeout)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shutdown profiling server: %w", err)
		}
	}
	return nil
}
