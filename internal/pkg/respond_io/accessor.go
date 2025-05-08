package respond_io

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/Southclaws/fault"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/httputil"
)

type Accessor interface {
	CreateContact(ctx context.Context, contact RespondContact) error
	GetContactByKey(ctx context.Context, key string, value string) (*RespondContact, error)
	GetWhatsAppChannelID(ctx context.Context) (int64, error)
	SendTemplateMessage(ctx context.Context, phone, template string, components *[]Component) error
}

type accessor struct {
	httpClient *httputil.HTTPClient
}

func NewAccessor(httpClient *httputil.HTTPClient) *accessor {
	return &accessor{
		httpClient: httpClient,
	}
}

func (a *accessor) CreateContact(ctx context.Context, contact RespondContact) error {
	_, err := a.httpClient.Request(ctx, http.MethodPost, fmt.Sprintf("/contact/phone:%s", contact.Phone), contact)
	return err
}

func (a *accessor) GetContactByKey(ctx context.Context, key string, value string) (*RespondContact, error) {
	// Supported keys: "phone", "email", "id"
	res, err := a.httpClient.Request(ctx, http.MethodGet, fmt.Sprintf("/contact/%s:%s", key, value), nil)
	if err != nil {
		return nil, fault.Wrap(fmt.Errorf("failed to get contact: %w", err))
	}
	var contact RespondContact
	if err := json.Unmarshal(res, &contact); err != nil {
		return nil, fault.Wrap(fmt.Errorf("failed to unmarshal response: %w", err))
	}
	return &contact, nil
}

func (a *accessor) GetWhatsAppChannelID(ctx context.Context) (int64, error) {
	res, err := a.httpClient.Request(ctx, http.MethodGet, "/space/channel", nil)
	if err != nil {
		return 0, fault.Wrap(fmt.Errorf("failed to fetch channels: %w", err))
	}

	var resp ChannelResponse
	if err := json.Unmarshal(res, &resp); err != nil {
		return 0, fault.Wrap(fmt.Errorf("failed to unmarshal channels response: %w", err))
	}

	for _, channel := range resp.Items {
		if channel.Source == "whatsapp_business" {
			return channel.ID, nil
		}
	}

	return 0, fault.Wrap(errors.New("whatsapp business channel not found"))
}

func (a *accessor) SendTemplateMessage(ctx context.Context, phone, template string, components *[]Component) error {
	channelID, err := a.GetWhatsAppChannelID(ctx)
	if err != nil {
		return fault.Wrap(err)
	}

	templateData := map[string]interface{}{
		"name":         template,
		"languageCode": "en",
	}

	if components != nil && len(*components) > 0 {
		templateData["components"] = components
	}

	payload := map[string]interface{}{
		"channelId": channelID,
		"message": map[string]interface{}{
			"type":     "whatsapp_template",
			"template": templateData,
		},
	}

	_, err = a.httpClient.Request(ctx, http.MethodPost, fmt.Sprintf("/contact/phone:%s/message", phone), payload)
	return err
}
