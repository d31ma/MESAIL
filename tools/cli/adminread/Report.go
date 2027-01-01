package adminread

import (
	"strings"

	"mesail.dev/tools/cli/command"
)

type Report[Item command.Data] struct {
	Items []Item `json:"items"`
	next  string
}

func (report Report[Item]) Text() string {
	return strings.Join(append(report.lines(), command.Following{Cursor: report.next}.Lines()...), "\n")
}

func (report Report[Item]) lines() []string {
	lines := []string{}
	for _, each := range report.Items {
		lines = append(lines, each.Text())
	}
	return lines
}
