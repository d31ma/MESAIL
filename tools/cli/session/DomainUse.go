package session

import "mesail.dev/tools/cli/command"

type DomainUse struct {
	Environment Environment
}

func (use DomainUse) Command() command.Command {
	return command.Command{
		Name:      "domain use",
		Summary:   "Switch the active domain",
		Risk:      command.Risks{}.Session(),
		Arguments: []string{"domain"},
		Flags:     []command.Flag{},
		Output:    Report{}.Fields(),
		Run:       use.answer,
	}
}

func (use DomainUse) answer(request command.Request) (command.Answer, error) {
	switched := func(held Held, key string) (Granted, error) {
		return held.Identity.Switch(key, request.Arguments[0])
	}
	report, err := Renewal{Environment: use.Environment}.Run(request, switched)
	return command.Answer{Data: report}, err
}
