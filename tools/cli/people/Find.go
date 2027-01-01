package people

import (
	"net/http"
	"net/url"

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
	client, err := session.Access{Environment: find.Environment}.Open(request)
	if err != nil {
		return command.Answer{}, err
	}
	call := server.Call{Method: http.MethodGet, Segments: []string{"directory", "members"}, Query: url.Values{"query": {request.Arguments[0]}}}
	page, err := server.Listing[Member]{Client: client, Call: call}.Read(selection)
	return command.Answer{Data: MemberReport{Items: page.Items, next: page.NextCursor}, NextCursor: page.NextCursor}, err
}
