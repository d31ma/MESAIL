package mail

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type List struct {
	Environment session.Environment
}

func (list List) Command() command.Command {
	return command.Command{
		Name:      "mail list",
		Summary:   "List your conversations",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{},
		Flags:     server.Selection{}.Flags(),
		Output: []command.Field{
			{Name: "items", Type: command.Types{}.List(), Summary: "Conversations with title, unread count and last time", Untrusted: true},
		},
		Run: list.answer,
	}
}

func (list List) answer(request command.Request) (command.Answer, error) {
	selection, err := server.Selection{}.Read(request)
	if err != nil {
		return command.Answer{}, err
	}
	messaging, err := Messaging{}.Open(list.Environment, request)
	if err != nil {
		return command.Answer{}, err
	}
	page, err := messaging.Conversations(selection)
	return command.Answer{Data: ConversationReport{Items: page.Items, next: page.NextCursor}, NextCursor: page.NextCursor}, err
}
