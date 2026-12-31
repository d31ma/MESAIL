package mail

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type Show struct {
	Environment session.Environment
}

func (show Show) Command() command.Command {
	return command.Command{
		Name:      "mail show",
		Summary:   "Show the email of one conversation, newest first",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{"conversation"},
		Flags:     server.Selection{}.Flags(),
		Output: []command.Field{
			{Name: "items", Type: command.Types{}.List(), Summary: "Email messages with sender, subject, text, attachments and checks", Untrusted: true},
			MessageReport{}.LeftOutField(),
		},
		Run: show.answer,
	}
}

func (show Show) answer(request command.Request) (command.Answer, error) {
	selection, err := server.Selection{}.Read(request)
	if err != nil {
		return command.Answer{}, err
	}
	messaging, err := Messaging{}.Open(show.Environment, request)
	if err != nil {
		return command.Answer{}, err
	}
	page, err := messaging.Messages(request.Arguments[0], selection)
	return command.Answer{Data: MessageReport{}.Of(page), NextCursor: page.NextCursor}, err
}
