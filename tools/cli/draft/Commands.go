package draft

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type Commands struct {
	Environment session.Environment
}

func (commands Commands) List() []command.Command {
	return []command.Command{
		New{}.Command(),
		Show{}.Command(),
		Check{Environment: commands.Environment}.Command(),
	}
}
