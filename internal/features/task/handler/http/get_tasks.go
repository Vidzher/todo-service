package task_handler_http

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	domain_task "github.com/Vidzher/todo-service/internal/core/domain/task"
)

type GetTasksResponse []domain_task.Task

// TODO: handler service errors
func (h *TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	var errs []error

	limit, err := getIntQueryParams(r, "limit")
	if err != nil {
		errs = append(errs, err)
		fmt.Println(err)
		return
	}

	offset, err := getIntQueryParams(r, "offset")
	if err != nil {
		errs = append(errs, err)
		fmt.Println(err)
		return
	}

	tasks, err := h.tService.ListPage("", "", "", limit, offset)
	if err != nil {
		fmt.Println(err)
		return
	}

	if err := json.NewEncoder(w).Encode(tasks); err != nil {
		fmt.Println(err)
		return
	}
}

func getIntQueryParams(r *http.Request, key string) (int, error) {
	query := r.URL.Query()
	raw := query.Get(key)
	param, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("failed to parse %s parameter: %w", key, err)
	}

	return param, nil
}
