package adminread

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type DomainList struct {
	Environment session.Environment
}

func (list DomainList) Command() command.Command {
	return command.Command{
		Name:      "admin domain list",
		Summary:   "List every domain of the server, for an operator",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{},
		Flags:     []command.Flag{},
		Output: []command.Field{
			{Name: "items", Type: command.Types{}.List(), Summary: "Domains with name, state, dkimSelector and dns", Untrusted: true},
		},
		Run: list.answer,
	}
}

func (list DomainList) answer(request command.Request) (command.Answer, error) {
	client, err := session.Access{Environment: list.Environment}.Open(request)
	if err != nil {
		return command.Answer{}, err
	}
	report := Report[Domain]{}
	err = client.Send(Route{}.To("domains"), &report.Items)
	report.Items = append([]Domain{}, report.Items...)
	return command.Answer{Data: report}, err
}
