package server

import (
	"fmt"
	"net/http"

	"github.com/Southclaws/fault/fctx"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/shopxr-lib/hera-product-configurator-server/api"

	auth "github.com/shopxr-lib/hera-product-configurator-server/internal/modules/auth"
	user "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/user"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/httputil"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/util"
)

type AuthHandler struct {
	module auth.Module
}

func NewAuthHandler(module auth.Module) *AuthHandler {
	return &AuthHandler{
		module: module,
	}
}

func (h *AuthHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	req := &api.RegisterRequest{}

	if err := render.Bind(r, req); err != nil {
		ec := fctx.Unwrap(err)
		render.Render(w, r, api.ErrInvalidRequest(err, api.WithMeta(ec)))
		return
	}

	token, newUser, err := h.module.RegisterUser(r.Context(), req.Name, req.Email, req.Password, user.RoleType(req.Role))
	if err != nil {
		ec := fctx.Unwrap(err)
		httputil.LoggerFromContext(r.Context()).Error(fmt.Sprintf("%+v: %+v", err, ec))
		render.Render(w, r, api.ErrServerError(err, api.WithErrMsg(err.Error())))
		return
	}

	render.Render(w, r, &api.AuthResponse{
		Response: api.Response{
			Message: "User registered successfully",
		},
		Token: token,
		User: api.UserResponse{
			ID:    newUser.ID.String(),
			Name:  newUser.Name,
			Email: newUser.Email,
			Role:  newUser.Role,
		},
	})
}

func (h *AuthHandler) LoginUser(w http.ResponseWriter, r *http.Request) {
	req := &api.LoginRequest{}

	if err := render.Bind(r, req); err != nil {
		ec := fctx.Unwrap(err)
		render.Render(w, r, api.ErrInvalidRequest(err, api.WithMeta(ec)))
		return
	}

	token, user, err := h.module.LoginUser(r.Context(), req.Email, req.Password)
	if err != nil {
		ec := fctx.Unwrap(err)
		httputil.LoggerFromContext(r.Context()).Error(fmt.Sprintf("%+v: %+v", err, ec))
		render.Render(w, r, api.ErrUnauthorized(err, api.WithErrMsg(err.Error())))
		return
	}

	render.Render(w, r, &api.AuthResponse{
		Response: api.Response{
			Message: "User authenticated successfully",
		},
		Token: token,
		User: api.UserResponse{
			ID:    user.ID.String(),
			Name:  user.Name,
			Email: user.Email,
			Role:  user.Role,
		},
	})
}

func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	req := &api.ForgotPasswordRequest{}
	if err := render.Bind(r, req); err != nil {
		ec := fctx.Unwrap(err)
		render.Render(w, r, api.ErrInvalidRequest(err, api.WithMeta(ec)))
		return
	}

	err := h.module.ForgotPassword(r.Context(), req.Email)
	if err != nil {
		ec := fctx.Unwrap(err)
		httputil.LoggerFromContext(r.Context()).Error(fmt.Sprintf("%+v: %+v", err, ec))
		render.Render(w, r, api.ErrUnauthorized(err, api.WithErrMsg(err.Error())))
		return
	}

	render.Render(w, r, &api.Response{
		Message: "Reset Password Link Sent To Your Email",
	})
}

func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	req := &api.ResetPasswordRequest{}
	if err := render.Bind(r, req); err != nil {
		ec := fctx.Unwrap(err)
		render.Render(w, r, api.ErrInvalidRequest(err, api.WithMeta(ec)))
		return
	}

	token, user, err := h.module.ResetPassword(r.Context(), req.ResetToken, req.NewPassword)
	if err != nil {
		ec := fctx.Unwrap(err)
		httputil.LoggerFromContext(r.Context()).Error(fmt.Sprintf("%+v: %+v", err, ec))
		render.Render(w, r, api.ErrUnauthorized(err, api.WithErrMsg(err.Error())))
		return
	}

	render.Render(w, r, &api.AuthResponse{
		Response: api.Response{
			Message: "Password has been reset successfully",
		},
		Token: token,
		User: api.UserResponse{
			ID:    user.ID.String(),
			Name:  user.Name,
			Email: user.Email,
			Role:  user.Role,
		},
	})
}

func (h *AuthHandler) ToggleApprove(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	updatedUser, err := h.module.ToggleApprove(r.Context(), userID)
	if err != nil {
		ec := fctx.Unwrap(err)
		render.Render(w, r, api.ErrInvalidRequest(err, api.WithMeta(ec)))
		return
	}

	var msg string
	if updatedUser.Approved != nil && *updatedUser.Approved {
		msg = "User approved successfully"
	} else {
		msg = "User disapproved successfully"
	}

	render.Render(w, r, &api.UpdateUserResponse{
		Response: api.Response{
			Message: msg,
		},
		User: updatedUser,
	})
}

func (h *AuthHandler) ToggleSoftDeleteUser(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "id")
	updatedUser, err := h.module.ToggleSoftDeleteUser(r.Context(), userID)
	if err != nil {
		ec := fctx.Unwrap(err)
		render.Render(w, r, api.ErrInvalidRequest(err, api.WithMeta(ec)))
		return
	}
	var msg string
	if updatedUser.DeletedAt == 0 {
		msg = "User deleted successfully"
	} else {
		msg = "User restored successfully"
	}
	render.Render(w, r, &api.UpdateUserResponse{
		Response: api.Response{
			Message: msg,
		},
		User: updatedUser,
	})
}

func (h *AuthHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	user, err := h.module.GetProfile(r.Context())
	if err != nil {
		ec := fctx.Unwrap(err)
		httputil.LoggerFromContext(r.Context()).Error(fmt.Sprintf("%+v: %+v", err, ec))
		render.Render(w, r, api.ErrUnauthorized(err, api.WithErrMsg(err.Error())))
		return
	}

	render.Render(w, r, &api.ProfileResponse{
		Response: api.Response{
			Message: "User profile retrieved successfully",
		},
		User: user,
	})
}

func (h *AuthHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	var (
		pagination = util.ParsePagination(r, true)
		filters    = ParseUserFilters(r)
	)
	users, totalPages, err := h.module.GetAllUsers(r.Context(), pagination, &filters)
	if err != nil {
		ec := fctx.Unwrap(err)
		httputil.LoggerFromContext(r.Context()).Error(fmt.Sprintf("%+v: %+v", err, ec))
		render.Render(w, r, api.ErrServerError(err, api.WithErrMsg(err.Error())))
		return
	}

	render.Render(w, r, &api.AllUsersResponse{
		Response: api.Response{
			Message: "Users retrieved successfully",
		},
		TotalPages: totalPages,
		Users:      users,
	})
}

func ParseUserFilters(r *http.Request) user.UserFilters {
	query := r.URL.Query()
	return user.UserFilters{
		Search:   util.ParseString(query.Get("search")),
		Approved: util.ParseBool(query.Get("approved")),
		Deleted:  util.ParseBool(query.Get("deleted")),
	}
}
