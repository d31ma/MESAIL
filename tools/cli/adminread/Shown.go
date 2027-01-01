package adminread

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type Shown[Item command.Data] struct {
	Environment session.Environment
	Segment     string
}

func (shown Shown[Item]) answer(request command.Request) (command.Answer, error) {
	client, err := session.Access{Environment: shown.Environment}.Open(request)
	if err != nil {
		return command.Answer{}, err
	}
	var item Item
	err = client.Send(Route{}.To(shown.Segment, request.Arguments[0]), &item)
	return command.Answer{Data: item}, err
}
