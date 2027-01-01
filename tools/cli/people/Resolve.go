package people

import (
	"net/http"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type Resolve struct {
	Environment session.Environment
}

func (resolve Resolve) Command() command.Command {
	return command.Command{
		Name:      "people resolve",
		Summary:   "Show what kind of address one address is",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{"address"},
		Flags:     []command.Flag{},
		Output: []command.Field{
			{Name: "recipients", Type: command.Types{}.List(), Summary: "Address, shown name, kind and allowed delivery", Untrusted: true},
		},
		Run: resolve.answer,
	}
}

func (resolve Resolve) answer(request command.Request) (command.Answer, error) {
	client, err := session.Access{Environment: resolve.Environment}.Open(request)
	if err != nil {
		return command.Answer{}, err
	}
	call := server.Call{
		Method:   http.MethodPost,
		Segments: []string{"directory", "recipients", "resolve"},
		Body:     ResolveRequest{Addresses: request.Arguments},
	}
	report := RecipientReport{Recipients: []Recipient{}}
	err = client.Send(call, &report)
	return command.Answer{Data: report}, err
}
