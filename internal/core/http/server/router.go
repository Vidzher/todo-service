package core_http_server

import (
	"fmt"
	"net/http"

	core_http_middleware "github.com/Vidzher/todo-service/internal/core/http"
)

type APIVersion string

var (
	ApiVersion1 = APIVersion("v1")
)

type APIVersionRouter struct {
	*http.ServeMux
	apiVersion APIVersion
}

func NewAPIVersionRouter(version APIVersion) *APIVersionRouter {
	return &APIVersionRouter{
		ServeMux:   http.NewServeMux(),
		apiVersion: version,
	}
}

func (r *APIVersionRouter) RegisterRoutes(routes ...Route) {
	r.registerRoutes(nil, routes...)
}

func (r *APIVersionRouter) RegisterProtectedRoutes(
	middleware core_http_middleware.Middleware,
	routes ...Route,
) {
	r.registerRoutes(middleware, routes...)
}

func (r *APIVersionRouter) registerRoutes(
	middleware core_http_middleware.Middleware,
	routes ...Route,
) {
	for _, route := range routes {
		pattern := fmt.Sprintf("%s %s", route.Method, route.Path)
		var handler http.Handler = route.Handler

		if middleware != nil {
			handler = middleware(handler)
		}

		r.Handle(pattern, handler)
	}
}
