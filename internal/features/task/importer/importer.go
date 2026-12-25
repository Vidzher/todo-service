package task_importer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/Vidzher/todo-service/internal/core/domain"
	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	"golang.org/x/sync/errgroup"
)

type ImportedTask struct {
	Title       string
	IsCompleted bool
	CreatedAt   time.Time
	CompletedAt *time.Time
	Deadline    time.Time
	Priority    domain_task.PriorityEnum
}

type TaskImporter struct {
	limit   int
	timeout time.Duration
}

func NewTaskImporter(limit int, timeout time.Duration) *TaskImporter {
	return &TaskImporter{limit: limit, timeout: timeout}
}

func (i *TaskImporter) Import(ctx context.Context, urls []string) ([]domain_task.Task, error) {
	if len(urls) == 0 {
		return nil, fmt.Errorf("empty urls: %w", core_errors.ErrInvalidArgs)
	}

	var mu sync.Mutex

	result := make([][]byte, 0, cap(urls))
	client := &http.Client{Timeout: i.timeout}

	eg, ctx := errgroup.WithContext(ctx)
	eg.SetLimit(i.limit)

	for _, url := range urls {
		eg.Go(func() error {
			data, err := i.fetchUrl(ctx, client, url)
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

	var importedTasks []ImportedTask
	for _, d := range result {
		var tmp []ImportedTask
		if err := json.Unmarshal(d, &tmp); err != nil {
			return nil, err
		}

		importedTasks = append(importedTasks, tmp...)
	}

	return toDomain(importedTasks)
}

func (i *TaskImporter) fetchUrl(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("cannot create request to %s: %w", url, err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to fetch %s: %v: %w",
			url,
			err,
			core_errors.ErrInvalidArgs,
		)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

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

func toDomain(imported []ImportedTask) ([]domain_task.Task, error) {
	tasks := make([]domain_task.Task, len(imported))

	for i, t := range imported {
		domainTask := domain_task.Task{
			ID:          domain.UninitializedID,
			Title:       t.Title,
			IsCompleted: t.IsCompleted,
			CreatedAt:   t.CreatedAt,
			CompletedAt: t.CompletedAt,
			Deadline:    domain_task.NewDeadline(t.Deadline),
			Priority:    domain_task.NewPriority(t.Priority),
		}

		if err := domainTask.Validate(); err != nil {
			return nil, fmt.Errorf("import task: %w", err)
		}

		tasks[i] = domainTask
	}

	return tasks, nil
}
