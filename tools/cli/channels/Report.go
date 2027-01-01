package channels

import (
	"fmt"
	"strings"

	"mesail.dev/tools/cli/command"
)

type Report struct {
	Items []Channel `json:"items"`
}

func (report Report) Text() string {
	return strings.Join(report.lines(), "\n")
}

func (report Report) lines() []string {
	lines := []string{}
	for _, each := range report.Items {
		lines = append(lines, report.line(each))
	}
	return lines
}

func (report Report) line(channel Channel) string {
	return command.Plain{}.Text(fmt.Sprintf("%s  %s  %s  %s  %s  %s%s", channel.ChannelID, channel.ConversationID,
		channel.Visibility, channel.Name, channel.EmailAddress, channel.Topic, report.mark(channel)))
}

func (Report) mark(channel Channel) string {
	if channel.Archived {
		return "  (archived)"
	}
	return ""
}
