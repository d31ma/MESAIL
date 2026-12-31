package mail

import (
	"fmt"
	"strings"

	"mesail.dev/tools/cli/command"
)

type ConversationReport struct {
	Items []Conversation `json:"items"`
	next  string
}

func (report ConversationReport) Text() string {
	return strings.Join(append(report.lines(), Footer{Next: report.next}.Lines()...), "\n")
}

func (report ConversationReport) lines() []string {
	lines := []string{}
	for _, each := range report.Items {
		lines = append(lines, report.line(each))
	}
	return lines
}

func (ConversationReport) line(conversation Conversation) string {
	return command.Plain{}.Text(fmt.Sprintf("%s  %s  %d unread  %s  %s", conversation.ConversationID,
		conversation.Kind, conversation.UnreadCount, conversation.LastMessageAt, conversation.Title))
}
