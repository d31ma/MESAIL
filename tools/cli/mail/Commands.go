package mail

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type Commands struct {
	Environment session.Environment
}

func (commands Commands) List() []command.Command {
	environment := commands.Environment
	return []command.Command{
		List{Environment: environment}.Command(),
		Show{Environment: environment}.Command(),
		Thread{Environment: environment}.Command(),
		MarkRead{Environment: environment}.Command(),
	}
}
