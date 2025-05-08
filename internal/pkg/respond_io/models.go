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

type Parameter struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type Component struct {
	Type       string      `json:"type"`
	Parameters []Parameter `json:"parameters,omitempty"`
	Text       string      `json:"text,omitempty"` // for footer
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
