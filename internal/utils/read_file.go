package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

func ReadFile[T any](path string) ([]T, error) {
	var result []T

	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("cannot read file: %s", path)
		}

	} else if len(data) > 0 {
		if err := json.Unmarshal(data, &result); err != nil {
			return nil, fmt.Errorf("unmarshall %s: %w", path, err)
		}
	}

	return result, nil
}
