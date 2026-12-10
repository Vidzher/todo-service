package task_handler_http

type TaskHandlerHTTP struct {
	tService TaskService
}

type TaskService interface{}

func NewTaskHandlerHTTP(tService TaskService) *TaskHandlerHTTP {
	return &TaskHandlerHTTP{tService: tService}
}

func (h *TaskHandlerHTTP) Routes() {}
