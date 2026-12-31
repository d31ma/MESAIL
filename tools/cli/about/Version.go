package about

import "mesail.dev/tools/cli/command"

type Version struct{}

func (version Version) Command() command.Command {
	return command.Command{
		Name:      "version",
		Summary:   "Print the version of this tool",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{},
		Flags:     []command.Flag{},
		Output: []command.Field{
			{Name: "name", Type: command.Types{}.Text(), Summary: "Name of this tool"},
			{Name: "version", Type: command.Types{}.Text(), Summary: "Version of this tool"},
		},
		Run: version.answer,
	}
}

func (Version) answer(command.Request) (command.Answer, error) {
	return command.Answer{Data: VersionReport{Name: command.Tool{}.Name(), Version: "development"}}, nil
}
