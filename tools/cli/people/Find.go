package people

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type Find struct {
	Environment session.Environment
}

func (find Find) Command() command.Command {
	return command.Command{
		Name:      "people find",
		Summary:   "Find people of your domain",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{"query"},
		Flags:     server.Selection{}.Flags(),
		Output: []command.Field{
			{Name: "items", Type: command.Types{}.List(), Summary: "People with id, shown name and address", Untrusted: true},
		},
		Run: find.answer,
	}
}

func (find Find) answer(request command.Request) (command.Answer, error) {
	selection, err := server.Selection{}.Read(request)
	if err != nil {
		return command.Answer{}, err
	}
	directory, err := Directory{}.Open(find.Environment, request)
	if err != nil {
		return command.Answer{}, err
	}
	page, err := directory.Members(request.Arguments[0], selection)
	return command.Answer{Data: MemberReport{Items: page.Items, next: page.NextCursor}, NextCursor: page.NextCursor}, err
}
