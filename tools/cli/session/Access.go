package session

import (
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
)

type Access struct {
	Environment Environment
}

func (access Access) Open(request command.Request) (server.Client, error) {
	return access.Client(request.Flags[command.GlobalFlags{}.Server().Name])
}

func (access Access) Client(serverFlag string) (server.Client, error) {
	lock, err := Lock{}.Held(access.Environment.Home)
	if err != nil {
		return server.Client{}, err
	}
	defer lock.Release()
	held, err := Held{}.Open(access.Environment, serverFlag)
	if err != nil {
		return server.Client{}, err
	}
	granted, err := held.Renewed(held.Refreshed)
	return access.Environment.Connector.Connect(held.Identity.Client.Address, granted.AccessToken), err
}
