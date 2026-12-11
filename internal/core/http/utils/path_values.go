package core_http_utils

import (
	"fmt"
	"net/http"
	"strconv"

	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
)

func GetIntPathValue(r *http.Request, key string) (int, error) {
	pathValue := r.PathValue(key)
	if pathValue == "" {
		return 0, fmt.Errorf(
			"path %s is empty: %w",
			key,
			core_errors.ErrInvalidArgs,
		)
	}

	v, err := strconv.Atoi(pathValue)
	if err != nil {
		return 0, fmt.Errorf(
			"path value=%s is not a valid integer: %w",
			pathValue,
			core_errors.ErrInvalidArgs,
		)
	}

	return v, nil
}
