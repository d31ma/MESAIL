package adminread

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type PersonList struct {
	Environment session.Environment
}

func (list PersonList) Command() command.Command {
	paged := PagedList[Person]{Environment: list.Environment, Segment: "people"}
	return command.Command{
		Name:      "admin person list",
		Summary:   "List every person of the server, for an operator",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{},
		Flags:     paged.flags(),
		Output: []command.Field{
			{Name: "items", Type: command.Types{}.List(), Summary: "People with username, shown name, domains and state", Untrusted: true},
		},
		Run: paged.answer,
	}
}
