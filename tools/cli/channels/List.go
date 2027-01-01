package channels

import (
	"net/http"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type List struct {
	Environment session.Environment
}

func (list List) Command() command.Command {
	return command.Command{
		Name:      "channel list",
		Summary:   "List the channels you can see",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{},
		Flags:     []command.Flag{},
		Output: []command.Field{
			{Name: "items", Type: command.Types{}.List(), Summary: "Channels with name, topic, visibility and conversation", Untrusted: true},
		},
		Run: list.answer,
	}
}

func (list List) answer(request command.Request) (command.Answer, error) {
	client, err := session.Access{Environment: list.Environment}.Open(request)
	if err != nil {
		return command.Answer{}, err
	}
	report := Report{}
	err = client.Send(server.Call{Method: http.MethodGet, Segments: []string{"channels"}}, &report.Items)
	report.Items = append([]Channel{}, report.Items...)
	return command.Answer{Data: report}, err
}
