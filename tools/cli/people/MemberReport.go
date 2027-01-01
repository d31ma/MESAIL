package people

import (
	"fmt"
	"strings"

	"mesail.dev/tools/cli/command"
)

type MemberReport struct {
	Items []Member `json:"items"`
	next  string
}

func (report MemberReport) Text() string {
	return strings.Join(append(report.lines(), command.Following{Cursor: report.next}.Lines()...), "\n")
}

func (report MemberReport) lines() []string {
	lines := []string{}
	for _, each := range report.Items {
		lines = append(lines, report.line(each))
	}
	return lines
}

func (MemberReport) line(member Member) string {
	return command.Plain{}.Text(fmt.Sprintf("%s  %s  %s", member.MemberID, member.PrimaryAddress, member.DisplayName))
}
