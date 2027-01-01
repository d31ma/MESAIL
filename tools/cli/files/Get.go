package files

import (
	"net/http"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type Get struct {
	Environment session.Environment
}

func (get Get) Command() command.Command {
	return command.Command{
		Name:      "attachment get",
		Summary:   "Save one attachment in a folder",
		Risk:      command.Risks{}.File(),
		Arguments: []string{"attachment"},
		Flags:     Options{}.Flags(),
		Output:    Saved{}.Fields(),
		Run:       get.answer,
	}
}

func (get Get) answer(request command.Request) (command.Answer, error) {
	identifier := request.Arguments[0]
	naming := func(header http.Header) string { return FileName{}.Offered(header, identifier) }
	call := server.Call{Method: http.MethodGet, Segments: []string{"attachments", identifier}}
	return Transfer{Environment: get.Environment, Naming: naming}.Save(request, call)
}
