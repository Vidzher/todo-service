package list_handler

import (
	"encoding/json"
	"net/http"

	domain_list "github.com/Vidzher/todo-service/internal/core/domain/list"
	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
)

type CreateListRequest struct {
	Name string `json:"name" validate:"required"`
}

func (h *ListHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	userID := domain_user.FromContext(ctx).ID
	responseHandler := core_http_response.NewHTTPResponseHandler(w, log)

	var req CreateListRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		responseHandler.ErrorResponse(
			http.StatusInternalServerError,
			"cannot decode json",
			err,
		)
		return
	}

	list := domain_list.NewList(req.Name)

	list, err := h.lService.Create(ctx, list, userID)
	if err != nil {
		responseHandler.ErrorResponse(
			http.StatusBadRequest,
			"create list",
			err,
		)
		return
	}

	responseHandler.JSONResponse(list, http.StatusCreated)
}
