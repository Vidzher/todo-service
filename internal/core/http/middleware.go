package core_http_middleware

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	domain_user "github.com/Vidzher/todo-service/internal/core/domain/user"
	core_http_response "github.com/Vidzher/todo-service/internal/core/http/response"
	core_logger "github.com/Vidzher/todo-service/internal/core/logger"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	RequestIDKey = "X-Request-ID"
	UserIDCookie = "user-id"
)

type Middleware func(http.Handler) http.Handler

type Cache[K comparable, V any] interface {
	GetOrLoad(
		ctx context.Context,
		k int,
		load func(ctx context.Context) (domain_user.User, error),
	) (domain_user.User, error)
}

type UserLoader interface {
	GetByID(ctx context.Context, id int) (domain_user.User, error)
}

func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get(RequestIDKey)
			if requestID == "" {
				requestID = uuid.NewString()
			}

			r.Header.Set(RequestIDKey, requestID)
			w.Header().Set(RequestIDKey, requestID)

			next.ServeHTTP(w, r)
		})
	}
}

func Logger(logger *core_logger.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := r.Header.Get(RequestIDKey)

			log := logger.With(
				zap.String("request_id", requestID),
				zap.String("url", r.URL.String()),
			)

			ctx := context.WithValue(r.Context(), "log", log)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func Trace() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			logger := core_logger.FromContext(ctx)
			rw := core_http_response.NewResponseWriter(w)
			before := time.Now()

			logger.Debug(
				">>> incoming HTTP request",
				zap.String("method", r.Method),
				zap.Time("time", before.UTC()),
			)

			next.ServeHTTP(rw, r)

			logger.Debug(
				"<<< completed HTTP request",
				zap.Int("statusCode", rw.GetStatusCodeOrPanic()),
				zap.Duration("latency", time.Since(before)),
			)
		})
	}
}

func Panic() Middleware {
	panic("not implemented")
}

func Auth(cache Cache[int, domain_user.User], loader UserLoader) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			logger := core_logger.FromContext(ctx)
			responseHandler := core_http_response.NewHTTPResponseHandler(w, logger)

			// TODO: fix query path comparison
			if r.URL.Path == "/api/v1/login" {
				next.ServeHTTP(w, r)
				return
			}

			cookie, err := r.Cookie(UserIDCookie)
			if err != nil {
				if errors.Is(err, http.ErrNoCookie) {
					logger.Logger.Error("cookie not found", zap.Error(err))
					responseHandler.ErrorResponse(
						http.StatusUnauthorized,
						"auth error",
						errors.New("invalid credentials"),
					)

					return
				}

				logger.Logger.Error("cookie err", zap.Error(err))
				responseHandler.ErrorResponse(
					http.StatusUnauthorized,
					"auth error",
					errors.New("invalid credentials"),
				)

				return
			}

			userID, err := strconv.Atoi(cookie.Value)
			if err != nil {
				logger.Logger.Error("cannot parse cookie", zap.Error(err))
				responseHandler.ErrorResponse(
					http.StatusBadRequest,
					"auth error",
					errors.New("invalid credentials"),
				)

				return
			}

			user, err := cache.GetOrLoad(ctx, userID, func(ctx context.Context) (domain_user.User, error) {
				return loader.GetByID(ctx, userID)
			})
			if err != nil {
				logger.Logger.Error("cannot parse cookie", zap.Error(err))
				responseHandler.ErrorResponse(
					http.StatusUnauthorized,
					"auth error",
					errors.New("invalid credentials"),
				)

				return
			}

			ctx = context.WithValue(r.Context(), "user", user)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
