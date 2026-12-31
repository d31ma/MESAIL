package session

import "mesail.dev/tools/cli/command"

type Commands struct {
	Environment Environment
}

func (commands Commands) List() []command.Command {
	environment := commands.Environment
	return []command.Command{
		SignIn{Environment: environment}.Command(),
		SignOut{Environment: environment}.Command(),
		Status{Environment: environment}.Command(),
		DomainList{Environment: environment}.Command(),
		DomainUse{Environment: environment}.Command(),
	}
}
