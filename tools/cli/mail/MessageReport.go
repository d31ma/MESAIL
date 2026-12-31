package mail

import (
	"slices"
	"strings"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
)

type MessageReport struct {
	Items       []Message `json:"items"`
	ChatLeftOut int       `json:"chatLeftOut"`
	next        string
}

func (report MessageReport) Of(page server.Page[Message]) MessageReport {
	emails := report.emails(page.Items)
	return MessageReport{Items: emails, ChatLeftOut: len(page.Items) - len(emails), next: page.NextCursor}
}

func (MessageReport) LeftOutField() command.Field {
	return command.Field{Name: "chatLeftOut", Type: command.Types{}.Number(), Summary: "Chat messages of this page that are not shown"}
}

func (report MessageReport) Text() string {
	footer := Footer{ChatLeftOut: report.ChatLeftOut, Next: report.next}
	return strings.Join(append(report.blocks(), footer.Lines()...), "\n")
}

func (MessageReport) emails(messages []Message) []Message {
	return slices.DeleteFunc(slices.Clone(messages), func(each Message) bool { return each.Email == nil })
}

func (report MessageReport) blocks() []string {
	blocks := []string{}
	for _, each := range report.Items {
		blocks = append(blocks, MessageText{Message: each}.String())
	}
	return blocks
}
