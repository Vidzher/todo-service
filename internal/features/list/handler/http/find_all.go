package list_handler_http

import (
	"errors"
	"net/http"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_http_utils "github.com/Vidzher/todo-service/internal/core/http/utils"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
)

func (h *ListHandler) FindAll(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)

	// TODO: return only available lists for user
	userID := domain_user.FromContext(ctx)
	_ = userID

	rHandler := core_http_response.NewHTTPResponseHandler(w, log)

	limit, err := core_http_utils.GetIntQueryParam(r, "limit")
	if err != nil {
		rHandler.ErrorResponse(http.StatusBadRequest,
			"invalid param",
			err,
		)
		return
	}
	offset, err := core_http_utils.GetIntQueryParam(r, "offset")
	if err != nil {
		rHandler.ErrorResponse(
			http.StatusBadRequest,
			"invalid param",
			err,
		)
		return
	}

	lists, err := h.lService.FindAll(ctx, limit, offset)
	if err != nil {
		if !errors.Is(err, core_errors.ErrInvalidArgs) {
			rHandler.ErrorResponse(
				http.StatusInternalServerError,
				"get lists",
				err,
			)
			return
		}

		rHandler.ErrorResponse(http.StatusBadRequest, "get lists", err)
		return
	}

	rHandler.JSONResponse(lists, http.StatusOK)
}
