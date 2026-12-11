package core_http_response

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type HTTPResponseHandler struct {
	w http.ResponseWriter
}

func NewHTTPResponseHandler(w http.ResponseWriter) *HTTPResponseHandler {
	return &HTTPResponseHandler{w: w}
}

// TODO: add logger
func (h *HTTPResponseHandler) JSONResponse(rBody any, statusCode int) {
	h.w.WriteHeader(statusCode)

	if err := json.NewEncoder(h.w).Encode(rBody); err != nil {
		fmt.Printf("encoding JSON: %s", err.Error())
		return
	}
}

func (h *HTTPResponseHandler) ErrorResponse(statusCode int, msg string, err error) {
	response := map[string]string{
		"message": msg,
		"error":   err.Error(),
	}

	h.JSONResponse(response, statusCode)
}
