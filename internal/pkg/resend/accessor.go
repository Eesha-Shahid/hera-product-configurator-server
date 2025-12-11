package resend

import (
	"context"
	"log/slog"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/resend/resend-go/v3"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/httputil"
)

var (
	ErrSendEmail = fault.New("failed to send email")
)

type Accessor interface {
	SendEmail(ctx context.Context, param *SendParam) error
}

type accessor struct {
	resendClient *resend.Client
}

func (a *accessor) SendEmail(ctx context.Context, param *SendParam) error {
	request := &resend.SendEmailRequest{
		From:    param.From.Name + " <" + param.From.Email + ">",
		To:      []string{param.To.Email},
		Subject: param.Subject,
		Text:    param.plainTextContent,
		Html:    param.htmlContent,
	}

	resp, err := a.resendClient.Emails.SendWithContext(ctx, request)

	ctxLogger := httputil.LoggerFromContext(ctx)
	logAttrs := []slog.Attr{
		slog.Any("request", request),
		slog.Any("response", resp),
		slog.String("api", "resend"),
	}
	ctxLogger.LogAttrs(ctx, slog.LevelInfo, "email_sent", logAttrs...)

	if err != nil {
		ctx = fctx.WithMeta(ctx, "error", err.Error())
		return fault.Wrap(ErrSendEmail, fctx.With(ctx))
	}

	if resp == nil || resp.Id == "" {
		ctx = fctx.WithMeta(ctx, "error", "empty response")
		return fault.Wrap(ErrSendEmail, fctx.With(ctx))
	}

	return nil
}

func NewAccessor(resend *resend.Client) *accessor {
	return &accessor{resendClient: resend}
}
