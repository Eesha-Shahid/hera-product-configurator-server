package sendgrid

type SendParam struct {
	From    Address
	To      Address
	Subject string
	Data    map[string]string

	plainTextContent string
	htmlContent      string
}

type Address struct {
	Name  string
	Email string
}
