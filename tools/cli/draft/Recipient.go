package draft

import "mesail.dev/tools/cli/command"

type Recipient struct {
	Address string `json:"address"`
	Role    string `json:"role"`
}

func (recipient Recipient) Label() string {
	return recipient.labels()[recipient.Role]
}

func (recipient Recipient) Line() string {
	return recipient.Label() + ": " + command.Plain{}.Text(recipient.Address)
}

func (Recipient) labels() map[string]string {
	options := Options{}
	return map[string]string{options.To().Name: "To", options.Cc().Name: "Cc", options.Bcc().Name: "Bcc"}
}
