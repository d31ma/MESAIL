package about

import (
	"slices"

	"mesail.dev/tools/cli/command"
)

type Describe struct{}

func (describe Describe) With(others []command.Command) []command.Command {
	own := describe.command()
	all := append(slices.Clone(others), own)
	all[len(others)].Run = describe.answer(all)
	return all
}

func (Describe) command() command.Command {
	return command.Command{
		Name:      "describe",
		Summary:   "Print every command, flag, output field and exit code",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{},
		Flags:     []command.Flag{},
		Output: []command.Field{
			{Name: "commands", Type: command.Types{}.List(), Summary: "Every command of this tool"},
			{Name: "globalFlags", Type: command.Types{}.List(), Summary: "Flags that every command takes"},
			{Name: "exitCodes", Type: command.Types{}.List(), Summary: "Every exit code and its meaning"},
		},
	}
}

func (Describe) answer(all []command.Command) func(command.Request) (command.Answer, error) {
	return func(command.Request) (command.Answer, error) {
		return command.Answer{Data: Description{
			Commands:    all,
			GlobalFlags: command.GlobalFlags{}.All(),
			ExitCodes:   command.ExitCodes{}.All(),
		}}, nil
	}
}
