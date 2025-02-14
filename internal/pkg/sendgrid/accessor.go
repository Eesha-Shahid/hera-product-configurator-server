package sendgrid

import (
	"context"
	"log/slog"
	"strconv"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/sendgrid/sendgrid-go"
	"github.com/sendgrid/sendgrid-go/helpers/mail"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/httputil"
)

var (
	ErrSendEmail = fault.New("failed to send email")
)

type Accessor interface {
	SendEmail(ctx context.Context, param *SendParam) error
}

type accessor struct {
	sendgridClient *sendgrid.Client
}

func (a *accessor) SendEmail(ctx context.Context, param *SendParam) error {
	from := mail.NewEmail(param.From.Name, param.From.Email)
	to := mail.NewEmail(param.To.Name, param.To.Email)
	message := mail.NewSingleEmail(from, param.Subject, to, param.plainTextContent, param.htmlContent)

	resp, err := a.sendgridClient.SendWithContext(ctx, message)

	ctxLogger := httputil.LoggerFromContext(ctx)
	logAttrs := []slog.Attr{
		slog.Any("request", message),
		slog.Any("response", resp),
		slog.String("api", "sendgrid"),
	}
	ctxLogger.LogAttrs(ctx, slog.LevelInfo, "", logAttrs...)

	if resp.StatusCode >= 400 {
		ctx = fctx.WithMeta(ctx, "body", resp.Body)
		ctx = fctx.WithMeta(ctx, "status_code", strconv.Itoa(resp.StatusCode))
		return fault.Wrap(ErrSendEmail, fctx.With(ctx))
	}

	return fault.Wrap(err)
}

func NewAccessor(sendgrid *sendgrid.Client) *accessor {
	return &accessor{
		sendgridClient: sendgrid,
	}
}
