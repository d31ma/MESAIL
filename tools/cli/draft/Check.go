package draft

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/people"
	"mesail.dev/tools/cli/session"
)

type Check struct {
	Environment session.Environment
}

func (check Check) Command() command.Command {
	return command.Command{
		Name:      "draft check",
		Summary:   "Ask the server about each recipient of a draft, nothing is sent",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{"file"},
		Flags:     []command.Flag{},
		Output: []command.Field{
			{Name: "recipients", Type: command.Types{}.List(), Summary: "Address, role, kind, shown name and allowed delivery", Untrusted: true},
		},
		Run: check.answer,
	}
}

func (check Check) answer(request command.Request) (command.Answer, error) {
	draft, err := File{Path: request.Arguments[0]}.Read()
	if err != nil {
		return command.Answer{}, err
	}
	directory, err := people.Directory{}.Open(check.Environment, request)
	if err != nil {
		return command.Answer{}, err
	}
	found, err := directory.Recipients(draft.Addresses())
	return command.Answer{Data: CheckReport{}.Of(draft.Recipients, found.Recipients)}, err
}
