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
	"github.com/rs/cors"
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
		k domain_user.UserID,
		load func(ctx context.Context) (domain_user.User, error),
	) (domain_user.User, error)
}

type UserLoader interface {
	GetByID(ctx context.Context, id domain_user.UserID) (domain_user.User, error)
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

			ctx := context.WithValue(r.Context(), core_logger.LoggerKey, log)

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

func Recover() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			log := core_logger.FromContext(ctx)
			rHandler := core_http_response.NewHTTPResponseHandler(w, log)

			defer func() {
				if p := recover(); p != nil {
					rHandler.ErrorResponse(
						http.StatusInternalServerError,
						http.StatusText(http.StatusInternalServerError),
						nil,
					)
					log.Logger.Panic("recovered panic", zap.Any("panic", p))
				}
			}()

			next.ServeHTTP(w, r)
		})
	}
}

func Auth(cache Cache[domain_user.UserID, domain_user.User], loader UserLoader) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			logger := core_logger.FromContext(ctx)
			responseHandler := core_http_response.NewHTTPResponseHandler(w, logger)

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

				logger.Error("cookie err", zap.Error(err))
				responseHandler.ErrorResponse(
					http.StatusUnauthorized,
					"auth error",
					errors.New("invalid credentials"),
				)

				return
			}

			rawUserID, err := strconv.Atoi(cookie.Value)
			if err != nil {
				logger.Error("cannot parse cookie", zap.Error(err), zap.String("cookie value", cookie.Value))
				responseHandler.ErrorResponse(
					http.StatusBadRequest,
					"auth error",
					errors.New("invalid credentials"),
				)

				return
			}
			userID := domain_user.UserID(rawUserID)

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

			ctx = context.WithValue(r.Context(), domain_user.UserKey, user)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func CORS() Middleware {
	opts := cors.Options{
		AllowedOrigins: []string{"http://localhost:5050"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{
			"Authorization",
			"Content-Type",
			RequestIDKey,
		},
		ExposedHeaders:   []string{RequestIDKey},
		AllowCredentials: true,
		MaxAge:           5,
		Debug:            true,
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			logger := core_logger.FromContext(ctx)
			opts.Logger = logger

			cors.New(opts).Handler(next).ServeHTTP(w, r)
		})
	}
}
