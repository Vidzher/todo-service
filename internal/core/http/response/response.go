package core_http_response

import (
	"encoding/json"
	"net/http"

	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
	"go.uber.org/zap"
)

type HTTPResponseHandler struct {
	w http.ResponseWriter
	*core_logger.Logger
}

func NewHTTPResponseHandler(w http.ResponseWriter, logger *core_logger.Logger) *HTTPResponseHandler {
	return &HTTPResponseHandler{w: w, Logger: logger}
}

func (h *HTTPResponseHandler) JSONResponse(rBody any, statusCode int) {
	h.w.WriteHeader(statusCode)

	if err := json.NewEncoder(h.w).Encode(rBody); err != nil {
		h.Logger.Error("encoding JSON", zap.Error(err))
		return
	}
}

func (h *HTTPResponseHandler) ErrorResponse(statusCode int, msg string, err error) {
	response := map[string]string{
		"message": msg,
		"error":   err.Error(),
	}

	h.Logger.Error("msg", zap.Error(err))
	h.JSONResponse(response, statusCode)
}
