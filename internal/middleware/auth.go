package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/Southclaws/fault/fctx"
	"github.com/go-chi/render"
	"github.com/shopxr-lib/hera-product-configurator-server/api"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/user"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/httputil"
	jwtutil "github.com/shopxr-lib/hera-product-configurator-server/lib/jwt"
)

type ctxUserKey struct{}

type UserContext struct {
	UserID string
	Email  string
	Role   string
}

func ContextUser(ctx context.Context, UserContext UserContext) context.Context {
	return context.WithValue(ctx, ctxUserKey{}, UserContext)
}

func UserFromContext(ctx context.Context) (UserContext, bool) {
	if ctx == nil {
		return UserContext{}, false
	}
	userCtx, ok := ctx.Value(ctxUserKey{}).(UserContext)
	return userCtx, ok
}

// AuthMiddleware verifies JWT token and adds user info to request context
func AuthMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				err := errors.New("authorization header is required")
				ec := fctx.Unwrap(err)
				httputil.LoggerFromContext(r.Context()).Error(fmt.Sprintf("%+v: %+v", err, ec))
				render.Render(w, r, api.ErrUnauthorized(err, api.WithErrMsg(err.Error())))
				return
			}

			// Extract the token from the Authorization header
			// Format: "Bearer {token}"
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				err := errors.New("authorization header format must be Bearer {token}")
				ec := fctx.Unwrap(err)
				httputil.LoggerFromContext(r.Context()).Error(fmt.Sprintf("%+v: %+v", err, ec))
				render.Render(w, r, api.ErrUnauthorized(err, api.WithErrMsg(err.Error())))
				return
			}

			tokenString := parts[1]
			claims, err := jwtutil.ValidateToken(tokenString)
			if err != nil {
				ec := fctx.Unwrap(err)
				httputil.LoggerFromContext(r.Context()).Error(fmt.Sprintf("%+v: %+v", err, ec))
				render.Render(w, r, api.ErrUnauthorized(err, api.WithErrMsg(err.Error())))
				return
			}

			// Add user info to request context
			userCtx := UserContext{UserID: claims.UserID, Role: claims.Role, Email: claims.Email}
			ctx := ContextUser(r.Context(), userCtx)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RoleRequired middleware restricts access to specific user roles
func RoleRequired(requiredRoles []user.RoleType) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userCtx, ok := UserFromContext(r.Context())
			if !ok {
				err := errors.New("user not authenticated")
				httputil.LoggerFromContext(r.Context()).Error(err.Error())
				render.Render(w, r, api.ErrUnauthorized(err, api.WithErrMsg(err.Error())))
				return
			}

			roleAllowed := false
			for _, role := range requiredRoles {
				if userCtx.Role == string(role) {
					roleAllowed = true
					break
				}
			}

			if !roleAllowed {
				err := errors.New("insufficient permissions")
				httputil.LoggerFromContext(r.Context()).Error(err.Error())
				render.Render(w, r, api.ErrForbidden(err, api.WithErrMsg(err.Error())))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
