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

func (h *ListHandler) Delete(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)

	// TODO: check if user can delete this list
	userID := domain_user.FromContext(ctx).ID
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

	if err := h.lService.Delete(ctx, domain_list.ListID(listID), userID); err != nil {
		var code int
		if errors.Is(err, core_errors.ErrNotFound) {
			code = http.StatusNotFound
		} else {
			code = http.StatusBadRequest
		}

		rHandler.ErrorResponse(code, "delete list", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
