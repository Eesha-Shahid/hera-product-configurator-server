package api

import (
	"net/http"

	"github.com/go-chi/render"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/contact"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/user"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/validator"
)

// ───────────────────── RESPONSE FUNCTIONS ──────────────────────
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

// ─────────────────────── ERROR HANDLING ────────────────────────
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

func ErrUnauthorized(err error, opts ...ResOpt) render.Renderer {
	ret := &Response{
		Err:            err,
		HTTPStatusCode: 401,
		ErrMsg:         "Unauthorized",
	}

	for _, opt := range opts {
		opt(ret)
	}

	return ret
}

func ErrForbidden(err error, opts ...ResOpt) render.Renderer {
	ret := &Response{
		Err:            err,
		HTTPStatusCode: 403,
		ErrMsg:         "Forbidden",
	}

	for _, opt := range opts {
		opt(ret)
	}

	return ret
}

func ErrRecordNotFound(err error, opts ...ResOpt) render.Renderer {
	ret := &Response{
		Err:            err,
		HTTPStatusCode: 404,
		ErrMsg:         "Record Not Found",
	}

	for _, opt := range opts {
		opt(ret)
	}

	return ret
}

// ────────────────────────── STRUCTS ───────────────────────────

// Product Set
type ProductSet struct {
	ID            int    `json:"id"`
	ProductSetKey string `json:"product_set_key"`
	Name          string `json:"name"`
	Logo          string `json:"logo"`
}

// Contact
type Contact struct {
	Name  string `json:"name" validate:"required"`
	Email string `json:"email" validate:"required,email"`
	Phone string `json:"phone" validate:"required,e164"`
}

// ────────────────────────── RESPONSE ───────────────────────────
type Response struct {
	Err            error  `json:"-"` // low-level runtime error
	HTTPStatusCode int    `json:"-"` // http response status code
	Message        string `json:"message,omitempty"`
	ErrMsg         string `json:"error,omitempty"`
	Meta           any    `json:"meta,omitempty"` // meta data
}

// Product Set
type GetProductSetResponse struct {
	Response
	ProductSets []*ProductSet `json:"product_sets"`
}

func (rd *GetProductSetResponse) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

// Configuration Sessions
type CreateConfigurationSessionResponse struct {
	Response
}

func (rd *CreateConfigurationSessionResponse) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

type GetConfigurationSessionResponse struct {
	Id       int    `json:"id"`
	Version  int    `json:"version"`
	Config   string `json:"config"`
	Metadata string `json:"metadata"`
}

func (rd *GetConfigurationSessionResponse) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

type UpdateConfigurationSessionResponse struct {
	Response
}

func (rd *UpdateConfigurationSessionResponse) Render(w http.ResponseWriter, r *http.Request) error {
	return nil
}

// User
type UserResponse struct {
	ID    string        `json:"id"`
	Name  string        `json:"name"`
	Email string        `json:"email"`
	Role  user.RoleType `json:"role"`
}
type AuthResponse struct {
	Response
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}
type ProfileResponse struct {
	Response
	User *user.User `json:"user"`
}
type AllUsersResponse struct {
	Response
	TotalPages int          `json:"total_pages"`
	Users      []*user.User `json:"users"`
}

type UpdateUserResponse struct {
	Response
	User *user.User `json:"user"`
}

// Contact
type AllContactsResponse struct {
	Response
	TotalPages int                `json:"total_pages"`
	Contacts   []*contact.Contact `json:"contacts"`
}

type UpdateContactResponse struct {
	Response
	Contact contact.Contact `json:"contact"`
}

type ContactStatsResponse struct {
	Response
	Stats contact.Stats `json:"stats"`
}

type BulkAssignContactsResponse struct {
	Response
	Updated int64 `json:"updated"`
}

// ────────────────────────── REQUEST ───────────────────────────

// Product Set
type GetProductSetRequest struct {
	ClientID int `json:"client_id" validate:"required"`
}

func (req *GetProductSetRequest) Bind(r *http.Request) error {
	return validator.HandleError(r.Context(), validator.Validate.Struct(req))
}

// Configuration Session
type UpdateConfigurationSessionRequest struct {
	SessionKey string `json:"session_key" validate:"required"`
	Config     string `json:"config" validate:"required"`
}

func (req *UpdateConfigurationSessionRequest) Bind(r *http.Request) error {
	return validator.HandleError(r.Context(), validator.Validate.Struct(req))
}

type CreateConfigurationSessionRequest struct {
	Config   string  `json:"config" validate:"required"`
	Metadata string  `json:"metadata"`
	Contact  Contact `json:"contact" validate:"required"`
	ClientID int     `json:"client_id" validate:"required"`
}

func (req *CreateConfigurationSessionRequest) Bind(r *http.Request) error {
	return validator.HandleError(r.Context(), validator.Validate.Struct(req))
}

type GetConfigurationSessionRequest struct {
	// ProductSetID int    `json:"product_set_id" validate:"required"`
	SessionKey string `json:"session_key" validate:"required"`
}

func (req *GetConfigurationSessionRequest) Bind(r *http.Request) error {
	return validator.HandleError(r.Context(), validator.Validate.Struct(req))
}

// User
type RegisterRequest struct {
	Name     string        `json:"name" validate:"required"`
	Email    string        `json:"email" validate:"required,email"`
	Password string        `json:"password" validate:"required,min=6"`
	Role     user.RoleType `json:"role" validate:"required,oneof=admin salesperson"`
}

func (req *RegisterRequest) Bind(r *http.Request) error {
	return validator.HandleError(r.Context(), validator.Validate.Struct(req))
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (req *LoginRequest) Bind(r *http.Request) error {
	return validator.HandleError(r.Context(), validator.Validate.Struct(req))
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

func (req *ForgotPasswordRequest) Bind(r *http.Request) error {
	return validator.HandleError(r.Context(), validator.Validate.Struct(req))
}

type ResetPasswordRequest struct {
	ResetToken  string `json:"reset_token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

func (req *ResetPasswordRequest) Bind(r *http.Request) error {
	return validator.HandleError(r.Context(), validator.Validate.Struct(req))
}

// Contact
type UpdateContactRequest struct {
	ID                          int        `json:"id"`
	CustomerBuyingPhase         *int       `json:"customer_buying_phase" validate:"omitempty"`
	KeyCollectionDate           *int64     `json:"key_collection_date" validate:"omitempty"`
	InterestedProducts          *string    `json:"interested_products" validate:"omitempty"`
	FollowedUpDate1             *int64     `json:"followed_up_date_1" validate:"omitempty"`
	FollowedUpDate2             *int64     `json:"followed_up_date_2" validate:"omitempty"`
	FollowedUpDate3             *int64     `json:"followed_up_date_3" validate:"omitempty"`
	VisitedShowroom             *bool      `json:"visited_showroom" validate:"omitempty"`
	NextShowroomAppointmentDate *int64     `json:"next_showroom_appointment_date" validate:"omitempty"`
	Purchased                   *bool      `json:"purchased" validate:"omitempty"`
	Notes                       *string    `json:"notes" validate:"omitempty"`
	SalesPerson                 *user.User `json:"sales_person,omitempty" validate:"omitempty"`
}

func (req *UpdateContactRequest) Bind(r *http.Request) error {
	return validator.HandleError(r.Context(), validator.Validate.Struct(req))
}

type BulkAssignContactsRequest struct {
	ContactIDs []int `json:"contact_ids" validate:"required,min=1,max=500,dive,gt=0"`
	// SalesPersonEmail is the salesperson to assign. Empty unassigns the leads.
	SalesPersonEmail string `json:"sales_person_email" validate:"omitempty,email"`
}

func (req *BulkAssignContactsRequest) Bind(r *http.Request) error {
	return validator.HandleError(r.Context(), validator.Validate.Struct(req))
}
