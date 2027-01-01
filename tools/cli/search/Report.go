package search

import (
	"fmt"
	"strings"

	"mesail.dev/tools/cli/command"
)

type Report struct {
	Items []Hit `json:"items"`
	next  string
}

func (report Report) Text() string {
	return strings.Join(append(report.lines(), command.Following{Cursor: report.next}.Lines()...), "\n")
}

func (report Report) lines() []string {
	lines := []string{}
	for _, each := range report.Items {
		lines = append(lines, report.line(each))
	}
	return lines
}

func (Report) line(hit Hit) string {
	return command.Plain{}.Text(fmt.Sprintf("%s  %s  %s  %s", hit.MessageID, hit.ConversationID, hit.CreatedAt, hit.Snippet))
}
