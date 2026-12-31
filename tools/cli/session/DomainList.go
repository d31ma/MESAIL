package session

import "mesail.dev/tools/cli/command"

type DomainList struct {
	Environment Environment
}

func (list DomainList) Command() command.Command {
	return command.Command{
		Name:      "domain list",
		Summary:   "List your domains",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{},
		Flags:     []command.Flag{},
		Output: []command.Field{
			{Name: "domains", Type: command.Types{}.List(), Summary: "Domains with admin, default and active marks", Untrusted: true},
		},
		Run: list.answer,
	}
}

func (list DomainList) answer(request command.Request) (command.Answer, error) {
	report, err := Renewal{Environment: list.Environment}.Run(request, Held.Refreshed)
	return command.Answer{Data: report.Domains()}, err
}
