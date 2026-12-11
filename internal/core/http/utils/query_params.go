package core_http_utils

import (
	"fmt"
	"net/http"
	"strconv"
)

func GetIntQueryParam(r *http.Request, key string) (int, error) {
	query := r.URL.Query()
	raw := query.Get(key)
	param, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("failed to parse %s parameter: %w\n", key, err)
	}

	return param, nil
}

func GetStringQueryParam(r *http.Request, key string) string {
	query := r.URL.Query()
	return query.Get(key)
}
