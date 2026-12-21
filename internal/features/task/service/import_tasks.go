package task_service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	"golang.org/x/sync/errgroup"
)

// TODO: limit and timeout from config
func (s *TaskService) ImportTasks(ctx context.Context, urls []string) ([]domain_task.Task, error) {
	var mu sync.Mutex

	result := make([][]byte, 0, cap(urls))
	client := &http.Client{Timeout: 5 * time.Second}

	eg, ctx := errgroup.WithContext(ctx)
	eg.SetLimit(5)

	for _, url := range urls {
		eg.Go(func() error {
			data, err := s.fetchUrl(ctx, client, url)
			if err != nil {
				return err
			}

			mu.Lock()
			result = append(result, data)
			mu.Unlock()

			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		return nil, err
	}

	tasks, err := s.tRepo.Import(ctx, result)

	return tasks, err
}

func (s *TaskService) fetchUrl(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create request to %s: %w", url, err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"resource %s responded with code %d: %w",
			url,
			resp.StatusCode,
			err,
		)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("cannot read body %s: %w", url, err)
	}

	return data, nil
}
