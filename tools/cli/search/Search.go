package search

import (
	"net/http"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type Search struct {
	Environment session.Environment
}

func (search Search) Command() command.Command {
	return command.Command{
		Name:      "search",
		Summary:   "Search your messages, newest first",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{"words"},
		Flags:     append(Filters{}.Flags(), server.Selection{}.Flags()...),
		Output: []command.Field{
			{Name: "items", Type: command.Types{}.List(), Summary: "Hits with message, conversation, short text and time", Untrusted: true},
		},
		Run: search.answer,
	}
}

func (search Search) answer(request command.Request) (command.Answer, error) {
	selection, err := server.Selection{}.Read(request)
	if err != nil {
		return command.Answer{}, err
	}
	client, err := session.Access{Environment: search.Environment}.Open(request)
	if err != nil {
		return command.Answer{}, err
	}
	call := server.Call{Method: http.MethodGet, Segments: []string{"search"}, Query: Filters{}.Query(request)}
	page, err := server.Listing[Hit]{Client: client, Call: call}.Read(selection)
	return command.Answer{Data: Report{Items: page.Items, next: page.NextCursor}, NextCursor: page.NextCursor}, err
}
