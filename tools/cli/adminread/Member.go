package adminread

import (
	"fmt"

	"mesail.dev/tools/cli/command"
)

type Member struct {
	MemberID       string `json:"memberId,omitempty"`
	Username       string `json:"username,omitempty"`
	DisplayName    string `json:"displayName"`
	PrimaryAddress string `json:"primaryAddress"`
	Admin          bool   `json:"admin,omitempty"`
	AccountManaged bool   `json:"accountManaged,omitempty"`
}

func (member Member) Text() string {
	return command.Plain{}.Text(fmt.Sprintf("%s  %s  %s  %s%s%s", member.MemberID, member.PrimaryAddress, member.Username,
		member.DisplayName, member.adminMark(), member.managedMark()))
}

func (member Member) adminMark() string {
	if member.Admin {
		return "  (admin)"
	}
	return ""
}

func (member Member) managedMark() string {
	if member.AccountManaged {
		return "  (account managed)"
	}
	return ""
}
