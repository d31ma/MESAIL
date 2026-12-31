package session

import "mesail.dev/tools/cli/command"

type Status struct {
	Environment Environment
}

func (status Status) Command() command.Command {
	return command.Command{
		Name:      "status",
		Summary:   "Show the server, person, domain and session kind",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{},
		Flags:     []command.Flag{},
		Output:    Report{}.Fields(),
		Run:       status.answer,
	}
}

func (status Status) answer(request command.Request) (command.Answer, error) {
	report, err := Renewal{Environment: status.Environment}.Run(request, Held.Refreshed)
	return command.Answer{Data: report}, err
}
