package configuration_session

type ConfigurationSession struct {
	Id        int
	Version   int
	Config    string
	Metadata  string
	ContactID int `json:"contact_id"`
	CreatedAt int `json:"created_at" gorm:"autoCreateTime"`
}

type CreateConfigurationSession struct {
	Config   string
	Metadata string
}

type Contact struct {
	Name  string
	Email string
	Phone string
}

type Metadata struct {
	FeeMap map[feeType]bool `json:"feeMap"`
}

type feeType string

const (
	installationFee feeType = "installation"
)
