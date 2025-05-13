package respond_io

type RespondContact struct {
	ID        int64    `json:"id"`
	FirstName string   `json:"firstName"`
	LastName  string   `json:"lastName"`
	Phone     string   `json:"phone"`
	Email     string   `json:"email"`
	Tags      []string `json:"tags"`
}

type SavedConfigPayload struct {
	Name        string `json:"name"`
	Phone       string `json:"phone"`
	ProductName string `json:"productName"`
	SessionLink string `json:"sessionLink"`
}

// Component Type
type ComponentType string

const (
	Header ComponentType = "header"
	Body   ComponentType = "body"
	Footer ComponentType = "footer"
)

// Format Type
type FormatType string

const (
	FormatText FormatType = "text"
)

// Parameter Type
type ParameterType string

const (
	Text ParameterType = "text"
)

type ComponentParameter struct {
	Type ParameterType `json:"type"`
	Text string        `json:"text"`
}
type Component struct {
	Type       ComponentType        `json:"type"`
	Format     FormatType           `json:"format,omitempty"`
	Text       string               `json:"text"`
	Parameters []ComponentParameter `json:"parameters,omitempty"`
}

// Template Payload
type TemplateMessagePayload struct {
	ChannelID int64        `json:"channelId"`
	Message   TemplateBody `json:"message"`
}

type TemplateBody struct {
	Type     string       `json:"type"`
	Template TemplateData `json:"template"`
}

type TemplateData struct {
	Name         string      `json:"name"`
	LanguageCode string      `json:"languageCode"`
	Components   []Component `json:"components"`
}

type Channel struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Source    string `json:"source"`
	CreatedAt int64  `json:"created_at"`
}

type ChannelResponse struct {
	Items []Channel `json:"items"`
}
