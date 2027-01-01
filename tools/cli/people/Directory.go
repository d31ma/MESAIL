package people

import (
	"net/http"
	"net/url"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type Directory struct {
	Client server.Client
}

func (Directory) Open(environment session.Environment, request command.Request) (Directory, error) {
	client, err := session.Access{Environment: environment}.Open(request)
	return Directory{Client: client}, err
}

func (directory Directory) Members(query string, selection server.Selection) (server.Page[Member], error) {
	call := directory.call(http.MethodGet, "members")
	call.Query = url.Values{"query": {query}}
	return server.Listing[Member]{Client: directory.Client, Call: call}.Read(selection)
}

func (directory Directory) Recipients(addresses []string) (RecipientReport, error) {
	call := directory.call(http.MethodPost, "recipients", "resolve")
	call.Body = ResolveRequest{Addresses: addresses}
	report := RecipientReport{}
	err := directory.Client.Send(call, &report)
	report.Recipients = append([]Recipient{}, report.Recipients...)
	return report, err
}

func (Directory) call(method string, further ...string) server.Call {
	return server.Call{Method: method, Segments: append([]string{"directory"}, further...)}
}
