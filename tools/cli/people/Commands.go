package people

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type Commands struct {
	Environment session.Environment
}

func (commands Commands) List() []command.Command {
	return []command.Command{
		Find{Environment: commands.Environment}.Command(),
		Resolve{Environment: commands.Environment}.Command(),
	}
}
