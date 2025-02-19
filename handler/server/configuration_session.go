package server

import (
	"fmt"
	"net/http"

	"github.com/Southclaws/fault/fctx"
	"github.com/go-chi/render"
	"github.com/shopxr-lib/hera-product-configurator-server/api"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/modules/configuration_session"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/httputil"
)

type ConfigurationSessionHandler struct {
	module configuration_session.Module
}

func (h *ConfigurationSessionHandler) Get(w http.ResponseWriter, r *http.Request) {
	req := &api.GetConfigurationSessionRequest{}

	if err := render.Bind(r, req); err != nil {
		ec := fctx.Unwrap(err)
		render.Render(w, r, api.ErrInvalidRequest(err, api.WithMeta(ec)))
		return
	}

	cs, err := h.module.GetConfigurationSession(r.Context(), req.SessionKey)
	if err != nil {
		ec := fctx.Unwrap(err)
		httputil.LoggerFromContext(r.Context()).Error(fmt.Sprintf("%+v: %+v", err, ec))
		render.Render(w, r, api.ErrServerError(err, api.WithErrMsg("Failed to get configuration session")))
		return
	}

	render.Render(w, r, &api.GetConfigurationSessionResponse{
		Id:       cs.Id,
		Version:  cs.Version,
		Config:   cs.Config,
		Metadata: cs.Metadata,
	})
}

func (h *ConfigurationSessionHandler) Update(w http.ResponseWriter, r *http.Request) {
	req := &api.UpdateConfigurationSessionRequest{}

	if err := render.Bind(r, req); err != nil {
		ec := fctx.Unwrap(err)
		render.Render(w, r, api.ErrInvalidRequest(err, api.WithMeta(ec)))
		return
	}

	err := h.module.UpdateConfigurationSession(r.Context(), req.SessionKey, req.Config)
	if err != nil {
		ec := fctx.Unwrap(err)
		httputil.LoggerFromContext(r.Context()).Error(fmt.Sprintf("%+v: %+v", err, ec))
		render.Render(w, r, api.ErrServerError(err, api.WithErrMsg("Failed to update configuration session")))
		return
	}

	render.Render(w, r, &api.UpdateConfigurationSessionResponse{
		Response: api.Response{
			Message: "Configuration session updated",
		},
	})
}

func (h *ConfigurationSessionHandler) Create(w http.ResponseWriter, r *http.Request) {
	req := &api.CreateConfigurationSessionRequest{}

	if err := render.Bind(r, req); err != nil {
		ec := fctx.Unwrap(err)
		httputil.LoggerFromContext(r.Context()).Error(fmt.Sprintf("%+v: %+v", err, ec))
		render.Render(w, r, api.ErrInvalidRequest(err, api.WithMeta(ec)))
		return
	}

	err := h.module.CreateConfigurationSession(
		r.Context(),
		configuration_session.CreateConfigurationSession{
			Config:   req.Config,
			Metadata: req.Metadata,
		},
		configuration_session.Contact{
			Name:  req.Contact.Name,
			Email: req.Contact.Email,
			Phone: req.Contact.Phone,
		},
		req.ClientID,
	)
	if err != nil {
		ec := fctx.Unwrap(err)
		httputil.LoggerFromContext(r.Context()).Error(fmt.Sprintf("%+v: %+v", err, ec))
		render.Render(w, r, api.ErrServerError(err, api.WithErrMsg("Failed to create configuration session")))
		return
	}

	render.Render(w, r, &api.CreateConfigurationSessionResponse{
		Response: api.Response{
			Message: "Configuration session created",
		},
	})
}

func NewConfigurationSessionHandler(module configuration_session.Module) *ConfigurationSessionHandler {
	return &ConfigurationSessionHandler{
		module: module,
	}
}
