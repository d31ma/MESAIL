package mail

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type Thread struct {
	Environment session.Environment
}

func (thread Thread) Command() command.Command {
	return command.Command{
		Name:      "mail thread",
		Summary:   "Show the email of the thread that holds one message",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{"message"},
		Flags:     server.Selection{}.Flags(),
		Output: []command.Field{
			{Name: "root", Type: command.Types{}.Object(), Summary: "First message of the thread, null for chat", Untrusted: true},
			{Name: "items", Type: command.Types{}.List(), Summary: "Email replies", Untrusted: true},
			MessageReport{}.LeftOutField(),
		},
		Run: thread.answer,
	}
}

func (thread Thread) answer(request command.Request) (command.Answer, error) {
	selection, err := server.Selection{}.Read(request)
	if err != nil {
		return command.Answer{}, err
	}
	messaging, err := Messaging{}.Open(thread.Environment, request)
	if err != nil {
		return command.Answer{}, err
	}
	return thread.read(messaging, request.Arguments[0], selection)
}

func (Thread) read(messaging Messaging, id string, selection server.Selection) (command.Answer, error) {
	asked, err := messaging.Message(id)
	if err != nil {
		return command.Answer{}, err
	}
	root, err := messaging.Root(asked)
	if err != nil {
		return command.Answer{}, err
	}
	page, err := messaging.Replies(root, selection)
	return command.Answer{Data: ThreadReport{}.Of(root, page), NextCursor: page.NextCursor}, err
}
