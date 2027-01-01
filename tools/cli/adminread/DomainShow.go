package adminread

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type DomainShow struct {
	Environment session.Environment
}

func (show DomainShow) Command() command.Command {
	return command.Command{
		Name:      "admin domain show",
		Summary:   "Show one domain, for an operator",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{"domain-id"},
		Flags:     []command.Flag{},
		Output: []command.Field{
			{Name: "domainId", Type: command.Types{}.Text(), Summary: "The domain", Untrusted: true},
			{Name: "name", Type: command.Types{}.Text(), Summary: "Name of the domain", Untrusted: true},
			{Name: "state", Type: command.Types{}.Text(), Summary: "pending, active, disabled or removing", Untrusted: true},
			{Name: "dkimSelector", Type: command.Types{}.Text(), Summary: "Selector of the signing key", Untrusted: true},
			{Name: "dns", Type: command.Types{}.Object(), Summary: "State of the mx, spf, dkim and dmarc records", Untrusted: true},
		},
		Run: Shown[Domain]{Environment: show.Environment, Segment: "domains"}.answer,
	}
}
