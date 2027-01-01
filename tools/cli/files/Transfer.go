package files

import (
	"net/http"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type Transfer struct {
	Environment session.Environment
	Naming      func(http.Header) string
}

func (transfer Transfer) Save(request command.Request, call server.Call) (command.Answer, error) {
	options, err := Options{}.Read(request)
	if err != nil {
		return command.Answer{}, err
	}
	response, err := transfer.opened(request, call)
	if err != nil {
		return command.Answer{}, err
	}
	defer response.Body.Close()
	saver := Saver{Folder: options.Folder, Checksum: options.Checksum, Largest: transfer.largest()}
	saved, err := saver.Save(transfer.Naming(response.Header), response.Body)
	return command.Answer{Data: saved}, err
}

func (transfer Transfer) opened(request command.Request, call server.Call) (*http.Response, error) {
	client, err := session.Access{Environment: transfer.Environment}.Open(request)
	if err != nil {
		return nil, err
	}
	link := Link{}
	if err := client.Send(call, &link); err != nil {
		return nil, err
	}
	return Fetcher{Address: client.Address}.Open(link)
}

func (Transfer) largest() int64 {
	const mostBytes = 256 << 20
	return mostBytes
}
