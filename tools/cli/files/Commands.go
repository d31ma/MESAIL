package files

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type Commands struct {
	Environment session.Environment
}

func (commands Commands) List() []command.Command {
	return []command.Command{
		Get{Environment: commands.Environment}.Command(),
		Original{Environment: commands.Environment}.Command(),
	}
}
