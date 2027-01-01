package draft

import "mesail.dev/tools/cli/command"

type New struct{}

func (creation New) Command() command.Command {
	return command.Command{
		Name:      "draft new",
		Summary:   "Write a draft to a new local file, nothing is sent",
		Risk:      command.Risks{}.File(),
		Arguments: []string{},
		Flags:     Options{}.All(),
		Output: []command.Field{
			{Name: "path", Type: command.Types{}.Text(), Summary: "The draft file"},
			{Name: "clientMessageId", Type: command.Types{}.Text(), Summary: "The identifier that stops a second copy"},
		},
		Run: creation.answer,
	}
}

func (New) answer(request command.Request) (command.Answer, error) {
	draft, err := Composer{}.Compose(request)
	if err != nil {
		return command.Answer{}, err
	}
	path := request.Flags[Options{}.Out().Name]
	err = File{Path: path}.Create(draft)
	return command.Answer{Data: Written{Path: path, ClientMessageID: draft.ClientMessageID}}, err
}
