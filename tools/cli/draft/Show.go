package draft

import "mesail.dev/tools/cli/command"

type Show struct{}

func (show Show) Command() command.Command {
	return command.Command{
		Name:      "draft show",
		Summary:   "Show a draft file, nothing is sent",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{"file"},
		Flags:     []command.Flag{},
		Output: []command.Field{
			{Name: "schema", Type: command.Types{}.Number(), Summary: "The form of the draft file"},
			{Name: "clientMessageId", Type: command.Types{}.Text(), Summary: "The identifier that stops a second copy", Untrusted: true},
			{Name: "recipients", Type: command.Types{}.List(), Summary: "Address and role", Untrusted: true},
			{Name: "email", Type: command.Types{}.Object(), Summary: "Subject and sender address", Untrusted: true},
			{Name: "body", Type: command.Types{}.Text(), Summary: "The text of the message", Untrusted: true},
		},
		Run: show.answer,
	}
}

func (Show) answer(request command.Request) (command.Answer, error) {
	draft, err := File{Path: request.Arguments[0]}.Read()
	return command.Answer{Data: draft}, err
}
