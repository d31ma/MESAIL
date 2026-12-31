package mail

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type MarkRead struct {
	Environment session.Environment
}

func (mark MarkRead) Command() command.Command {
	text := command.Types{}.Text()
	return command.Command{
		Name:      "mail mark-read",
		Summary:   "Move your read position to one message",
		Risk:      command.Risks{}.Mark(),
		Arguments: []string{"conversation", "message"},
		Flags:     []command.Flag{},
		Output: []command.Field{
			{Name: "conversationId", Type: text, Summary: "The conversation"},
			{Name: "messageId", Type: text, Summary: "The message now marked as read"},
		},
		Run: mark.answer,
	}
}

func (mark MarkRead) answer(request command.Request) (command.Answer, error) {
	messaging, err := Messaging{}.Open(mark.Environment, request)
	if err != nil {
		return command.Answer{}, err
	}
	marked := Marked{ConversationID: request.Arguments[0], MessageID: request.Arguments[1]}
	return command.Answer{Data: marked}, messaging.MarkRead(marked.ConversationID, marked.MessageID)
}
