package mail

import "mesail.dev/tools/cli/server"

type ThreadReport struct {
	Root        *Message  `json:"root"`
	Items       []Message `json:"items"`
	ChatLeftOut int       `json:"chatLeftOut"`
	next        string
}

func (report ThreadReport) Of(root Message, page server.Page[Message]) ThreadReport {
	replies := MessageReport{}.Of(page)
	first := MessageReport{}.Of(server.Page[Message]{Items: []Message{root}})
	return ThreadReport{
		Root:        report.only(first.Items),
		Items:       replies.Items,
		ChatLeftOut: replies.ChatLeftOut + first.ChatLeftOut,
		next:        page.NextCursor,
	}
}

func (report ThreadReport) Text() string {
	shown := MessageReport{Items: report.all(), ChatLeftOut: report.ChatLeftOut, next: report.next}
	return shown.Text()
}

func (ThreadReport) only(messages []Message) *Message {
	if len(messages) == 0 {
		return nil
	}
	return &messages[0]
}

func (report ThreadReport) all() []Message {
	if report.Root == nil {
		return report.Items
	}
	return append([]Message{*report.Root}, report.Items...)
}
