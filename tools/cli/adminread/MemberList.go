package adminread

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type MemberList struct {
	Environment session.Environment
}

func (list MemberList) Command() command.Command {
	paged := PagedList[Member]{Environment: list.Environment, Segment: "members"}
	return command.Command{
		Name:      "admin member list",
		Summary:   "List the members of your domain, an admin also sees the account fields",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{},
		Flags:     paged.flags(),
		Output: []command.Field{
			{Name: "items", Type: command.Types{}.List(), Summary: "Members with address and shown name, for an admin also username and marks", Untrusted: true},
		},
		Run: paged.answer,
	}
}
