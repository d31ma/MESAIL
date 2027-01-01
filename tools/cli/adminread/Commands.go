package adminread

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type Commands struct {
	Environment session.Environment
}

func (commands Commands) List() []command.Command {
	return []command.Command{
		DomainList{Environment: commands.Environment}.Command(),
		DomainShow{Environment: commands.Environment}.Command(),
		PersonList{Environment: commands.Environment}.Command(),
		MemberList{Environment: commands.Environment}.Command(),
		MemberShow{Environment: commands.Environment}.Command(),
	}
}
