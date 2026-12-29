package list_handler_http

import (
	"errors"
	"net/http"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_errors "github.com/Vidzher/todo-service/internal/core/errors"
	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_http_utils "github.com/Vidzher/todo-service/internal/core/http/utils"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
)

func (h *ListHandler) FindOne(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)

	// TODO: check is this user can get this list
	userID := domain_user.FromContext(ctx).ID
	_ = userID

	rHandler := core_http_response.NewHTTPResponseHandler(w, log)

	listID, err := core_http_utils.GetIntPathValue(r, "id")
	if err != nil {
		rHandler.ErrorResponse(
			http.StatusBadRequest,
			"failed to get path values",
			err,
		)
		return
	}

	list, err := h.lService.FindOne(ctx, domain_list.ListID(listID))
	if err != nil {
		var code int
		if errors.Is(err, core_errors.ErrNotFound) {
			code = http.StatusNotFound
		} else {
			code = http.StatusBadRequest
		}
		rHandler.ErrorResponse(code, "find list", err)

		return
	}

	rHandler.JSONResponse(list, http.StatusOK)
}
