package utils

import (
	"encoding/json"
	"os"
)

func WriteToJSON[T any](data []T, path string) error {
	d, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		return err
	}

	if err := os.WriteFile(path, d, 0755); err != nil {
		return err
	}

	return nil
}
