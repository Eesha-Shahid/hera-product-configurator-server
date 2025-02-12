package api

import (
	"net/http"

	"github.com/go-chi/render"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/validator"
)

type GetProductSetRequest struct {
	ClientID int `json:"client_id" validate:"required"`
}

func (req *GetProductSetRequest) Bind(r *http.Request) error {
	return validator.HandleError(r.Context(), validator.Validate.Struct(req))
}

type GetProductSetResponse struct {
	Response
	ProductSets []*ProductSet `json:"product_sets"`
}

func (rd *GetProductSetResponse) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

type ProductSet struct {
	ID            int    `json:"id"`
	ProductSetKey string `json:"product_set_key"`
	Name          string `json:"name"`
	Logo          string `json:"logo"`
}

type GetConfigurationSessionRequest struct {
	ProductSetID int    `json:"product_set_id" validate:"required"`
	SessionKey   string `json:"session_key" validate:"required"`
}

func (req *GetConfigurationSessionRequest) Bind(r *http.Request) error {
	return validator.HandleError(r.Context(), validator.Validate.Struct(req))
}

type GetConfigurationSessionResponse struct {
	Id      int    `json:"id"`
	Version int    `json:"version"`
	Config  string `json:"config"`
}

func (rd *GetConfigurationSessionResponse) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

type UpdateConfigurationSessionRequest struct {
	ProductSetID int    `json:"product_set_id" validate:"required"`
	SessionKey   string `json:"session_key" validate:"required"`
	Config       string `json:"config" validate:"required"`
}

func (req *UpdateConfigurationSessionRequest) Bind(r *http.Request) error {
	return validator.HandleError(r.Context(), validator.Validate.Struct(req))
}

type UpdateConfigurationSessionResponse struct {
	Response
}

func (rd *UpdateConfigurationSessionResponse) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

type CreateConfigurationSessionRequest struct {
	ProductSetID int     `json:"product_set_id" validate:"required"`
	Config       string  `json:"config" validate:"required"`
	Contact      Contact `json:"contact" validate:"required"`
}

type Contact struct {
	Name  string `json:"name" validate:"required"`
	Email string `json:"email" validate:"required,email"`
	Phone string `json:"phone" validate:"required,e164"`
}

func (req *CreateConfigurationSessionRequest) Bind(r *http.Request) error {
	return validator.HandleError(r.Context(), validator.Validate.Struct(req))
}

type CreateConfigurationSessionResponse struct {
	Response
}

func (rd *CreateConfigurationSessionResponse) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

func ErrInvalidRequest(err error, opts ...ResOpt) render.Renderer {
	ret := &Response{
		Err:            err,
		HTTPStatusCode: 400,
		ErrMsg:         "Invalid request",
	}

	for _, opt := range opts {
		opt(ret)
	}

	return ret
}

func ErrServerError(err error, opts ...ResOpt) render.Renderer {
	ret := &Response{
		Err:            err,
		HTTPStatusCode: 500,
	}

	for _, opt := range opts {
		opt(ret)
	}

	return ret
}

type Response struct {
	Err            error  `json:"-"` // low-level runtime error
	HTTPStatusCode int    `json:"-"` // http response status code
	Message        string `json:"message,omitempty"`
	ErrMsg         string `json:"error,omitempty"`
	Meta           any    `json:"meta,omitempty"` // meta data
}

func (e *Response) Render(w http.ResponseWriter, r *http.Request) error {
	if e.HTTPStatusCode == 0 {
		e.HTTPStatusCode = 200
	}

	render.Status(r, e.HTTPStatusCode)
	return nil
}

type ResOpt func(*Response)

func WithMeta(meta any) ResOpt {
	return func(r *Response) {
		r.Meta = meta
	}
}

func WithErrMsg(msg string) ResOpt {
	return func(r *Response) {
		r.ErrMsg = msg
	}
}
