package people

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type Resolve struct {
	Environment session.Environment
}

func (resolve Resolve) Command() command.Command {
	return command.Command{
		Name:      "people resolve",
		Summary:   "Show what kind of address one address is",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{"address"},
		Flags:     []command.Flag{},
		Output: []command.Field{
			{Name: "recipients", Type: command.Types{}.List(), Summary: "Address, shown name, kind and allowed delivery", Untrusted: true},
		},
		Run: resolve.answer,
	}
}

func (resolve Resolve) answer(request command.Request) (command.Answer, error) {
	directory, err := Directory{}.Open(resolve.Environment, request)
	if err != nil {
		return command.Answer{}, err
	}
	report, err := directory.Recipients(request.Arguments)
	return command.Answer{Data: report}, err
}
