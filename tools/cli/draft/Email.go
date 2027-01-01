package draft

type Email struct {
	Subject     string `json:"subject"`
	FromAddress string `json:"fromAddress,omitempty"`
}
