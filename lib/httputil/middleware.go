package httputil

import (
	"context"
	"net/http"

	"log/slog"

	"github.com/go-chi/chi/v5/middleware"
)

type ctxLoggerKey struct{}

func ContextLogger(logger *slog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqID := middleware.GetReqID(r.Context())

			ctxLogger := logger.With(slog.String("request_id", reqID))

			ctx := context.WithValue(r.Context(), ctxLoggerKey{}, ctxLogger)
			r = r.WithContext(ctx)
			next.ServeHTTP(w, r)
		})
	}
}

func LoggerFromContext(ctx context.Context) *slog.Logger {
	if ctx == nil {
		return nil
	}

	logger, ok := ctx.Value(ctxLoggerKey{}).(*slog.Logger)
	if !ok {
		return nil
	}

	return logger
}

func SetHeaderRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := middleware.GetReqID(r.Context())
		w.Header().Set(middleware.RequestIDHeader, reqID)
		next.ServeHTTP(w, r)
	})
}

type versionCtxKey struct{}

func SetVersion(version int) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := context.WithValue(r.Context(), versionCtxKey{}, version)
			r = r.WithContext(ctx)
			next.ServeHTTP(w, r)
		})
	}
}

func VersionFromContext(ctx context.Context) int {
	if ctx == nil {
		return 0
	}

	version, ok := ctx.Value(versionCtxKey{}).(int)
	if !ok {
		return 0
	}

	return version
}
