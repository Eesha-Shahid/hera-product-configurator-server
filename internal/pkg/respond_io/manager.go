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
	return m.accessor.SendTemplateMessage(ctx, payload.Phone, "saved_configuration", []Component{
		{
			Type:   Header,
			Format: FormatText,
			Text:   "Your Design is Ready!",
		},
		{
			Type: Body,
			Text: "Hi {{1}},\n\nGreat news! 🎉 Your {{2}} design has been successfully saved.\n\nYou can view or access it anytime using the link below:\n{{3}}",
			Parameters: []ComponentParameter{
				{Type: Text, Text: payload.Name},
				{Type: Text, Text: payload.ProductName},
				{Type: Text, Text: payload.SessionLink},
			},
		},
		{
			Type: Footer,
			Text: "If you have any questions, feel free to reach out.",
		},
	})
}

func (m *manager) SendAppointmentLink(ctx context.Context, phone string) error {
	bodyText := `HERA Bathroom has a physical showroom known as the HERA Bathroom Experience Center.
		📍 Address: 601 MacPherson Road, #04-24 Grantral Mall/Complex, Singapore 368242
		🗺 Google Map: https://maps.app.goo.gl/VrJ6myNh7Xr2vgiHA

		🕒 Opening Hours:
		• Tuesday to Friday: 11:30 AM – 8:00 PM
		• Monday, Saturday & Sunday: 11:30 AM – 7:00 PM
		⛔ Closed on public holidays

		📅 You can book an appointment to visit the showroom at this link:
		https://koalendar.com/e/hera-bathroom-appointment`

	return m.accessor.SendTemplateMessage(ctx, phone, "showroom_appointment", []Component{
		{
			Type:   Header,
			Format: FormatText,
			Text:   "Visit Our Showroom",
		},
		{
			Type: Body,
			Text: bodyText,
		},
	})
}
