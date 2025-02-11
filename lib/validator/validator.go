package validator

import (
	"context"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/go-playground/validator/v10"
)

var Validate *validator.Validate

func init() {
	Validate = validator.New(validator.WithRequiredStructEnabled())
}

func HandleError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}

	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return fault.Wrap(err)
	}

	for _, e := range validationErrors {
		ctx = fctx.WithMeta(ctx, e.Field(), e.Tag())
	}

	return fault.Wrap(err, fctx.With(ctx))
}
