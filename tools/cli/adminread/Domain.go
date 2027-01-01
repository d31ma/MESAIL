package adminread

import (
	"fmt"

	"mesail.dev/tools/cli/command"
)

type Domain struct {
	DomainID     string   `json:"domainId"`
	Name         string   `json:"name"`
	State        string   `json:"state"`
	DkimSelector string   `json:"dkimSelector"`
	DNS          DnsState `json:"dns"`
}

func (domain Domain) Text() string {
	return command.Plain{}.Text(fmt.Sprintf("%s  %s  %s  %s  %s", domain.DomainID, domain.State, domain.Name,
		domain.DkimSelector, domain.DNS.Text()))
}
