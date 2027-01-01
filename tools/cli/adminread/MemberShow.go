package adminread

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type MemberShow struct {
	Environment session.Environment
}

func (show MemberShow) Command() command.Command {
	return command.Command{
		Name:      "admin member show",
		Summary:   "Show one member of your domain",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{"member-id"},
		Flags:     []command.Flag{},
		Output: []command.Field{
			{Name: "memberId", Type: command.Types{}.Text(), Summary: "The member", Untrusted: true},
			{Name: "displayName", Type: command.Types{}.Text(), Summary: "Shown name", Untrusted: true},
			{Name: "primaryAddress", Type: command.Types{}.Text(), Summary: "Main address", Untrusted: true},
		},
		Run: Shown[Member]{Environment: show.Environment, Segment: "members"}.answer,
	}
}
