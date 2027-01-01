package files

import (
	"net/http"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type Original struct {
	Environment session.Environment
}

func (original Original) Command() command.Command {
	return command.Command{
		Name:      "mail original",
		Summary:   "Save the raw email of one message in a folder",
		Risk:      command.Risks{}.File(),
		Arguments: []string{"message"},
		Flags:     Options{}.Flags(),
		Output:    Saved{}.Fields(),
		Run:       original.answer,
	}
}

func (original Original) answer(request command.Request) (command.Answer, error) {
	identifier := request.Arguments[0]
	naming := func(http.Header) string { return FileName{}.Email(identifier) }
	call := server.Call{Method: http.MethodGet, Segments: []string{"messaging", "messages", identifier, "original"}}
	return Transfer{Environment: original.Environment, Naming: naming}.Save(request, call)
}
