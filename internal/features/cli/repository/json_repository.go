package cli_json_repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
)

type TaskJSONRepository struct {
	filePath string
}

func NewJSONRepository(path string) *TaskJSONRepository {
	return &TaskJSONRepository{filePath: path}
}

func (r *TaskJSONRepository) Add(task domain_task.Task) error {
	var tasks []domain_task.Task

	tasks, err := r.List()
	if err != nil {
		return err
	}

	if len(tasks) == 0 {
		task.ID = 1
	} else {
		task.ID = tasks[len(tasks)-1].ID + 1
	}
	tasks = append(tasks, task)

	if err := r.writeToJSON(tasks); err != nil {
		return errors.New("failed to write to JSON")
	}

	return nil
}

func (r *TaskJSONRepository) List() ([]domain_task.Task, error) {
	var tasks []domain_task.Task

	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("cannot read file: %s", r.filePath)
		}

	} else if len(data) > 0 {
		if err := json.Unmarshal(data, &tasks); err != nil {
			return nil, fmt.Errorf("unmarshall %s: %w", r.filePath, err)
		}
	}

	return tasks, nil
}

func (r *TaskJSONRepository) Done(taskID int) error {
	tasks, err := r.List()
	if err != nil {
		return err
	}

	found := false
	for i, task := range tasks {
		if task.ID == taskID {
			now := time.Now()
			tasks[i].IsCompleted = true
			tasks[i].CompletedAt = &now
			found = true

			break
		}
	}

	if !found {
		return fmt.Errorf("%w: %d", core_errors.ErrNotFound, taskID)
	}

	if err := r.writeToJSON(tasks); err != nil {
		return fmt.Errorf("failed to write to JSON: %w", err)
	}

	return nil
}

func (r *TaskJSONRepository) Delete(taskID int) error {
	tasks, err := r.List()
	if err != nil {
		return err
	}

	found := false
	for i, task := range tasks {
		if task.ID == taskID {
			tasks = slices.Delete(tasks, i, i+1)
			found = true
		}
	}

	if !found {
		return fmt.Errorf("%w: %d", core_errors.ErrNotFound, taskID)
	}

	if err := r.writeToJSON(tasks); err != nil {
		return fmt.Errorf("failed to write to JSON: %w", err)
	}

	return nil
}

func (r *TaskJSONRepository) writeToJSON(tasks []domain_task.Task) error {
	d, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(r.filePath, d, 0755); err != nil {
		return err
	}

	return nil
}
