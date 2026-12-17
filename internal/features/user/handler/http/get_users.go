package user_handler_http

import (
	"errors"
	"net/http"

	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_http_utils "github.com/Vidzher/todo-service/internal/core/http/utils"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
)

func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	logger := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(w, logger)

	limit, err := core_http_utils.GetIntQueryParam(r, "limit")
	if err != nil {
		responseHandler.ErrorResponse(http.StatusBadRequest,
			"invalid param",
			err,
		)
		return
	}
	offset, err := core_http_utils.GetIntQueryParam(r, "offset")
	if err != nil {
		responseHandler.ErrorResponse(
			http.StatusBadRequest,
			"invalid param",
			err,
		)
		return
	}

	users, err := h.uService.List(ctx, limit, offset)
	if err != nil {
		if !errors.Is(err, core_errors.ErrInvalidArgs) {
			responseHandler.ErrorResponse(
				http.StatusInternalServerError,
				"get users",
				err,
			)
			return
		}

		responseHandler.ErrorResponse(http.StatusBadRequest, "get tasks", err)
	}

	responseHandler.JSONResponse(users, http.StatusOK)
}
