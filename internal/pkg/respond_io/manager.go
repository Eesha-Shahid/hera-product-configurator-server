package respond_io

import (
	"context"
)

type Manager interface {
	CreateContact(ctx context.Context, contact RespondContact) error
	GetContactByKey(ctx context.Context, key string, value string) (*RespondContact, error)
	SendSavedConfiguration(ctx context.Context, savedConfigPayload SavedConfigPayload) error
	SendAppointmentLink(ctx context.Context, phone string) error
}

type manager struct {
	accessor Accessor
}

func NewManager(accessor Accessor) *manager {
	return &manager{
		accessor: accessor,
	}
}

func (m *manager) CreateContact(ctx context.Context, contact RespondContact) error {
	return m.accessor.CreateContact(ctx, contact)
}

func (m *manager) GetContactByKey(ctx context.Context, key string, value string) (*RespondContact, error) {
	return m.accessor.GetContactByKey(ctx, key, value)
}

func (m *manager) SendSavedConfiguration(ctx context.Context, payload SavedConfigPayload) error {
	return m.accessor.SendTemplateMessage(ctx, payload.Phone, "saved_configuration", &[]Component{
		{
			Type: "body",
			Parameters: []Parameter{
				{Type: "text", Text: payload.Name},
				{Type: "text", Text: payload.ProductName},
				{Type: "text", Text: payload.SessionLink},
			},
		},
		{
			Type: "footer",
			Text: "If you have any questions, feel free to reach out.",
		},
	})
}

func (m *manager) SendAppointmentLink(ctx context.Context, phone string) error {
	return m.accessor.SendTemplateMessage(ctx, phone, "showroom_appointment", nil)
}
