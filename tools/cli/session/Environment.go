package session

import (
	"os"

	"mesail.dev/tools/cli/keystore"
	"mesail.dev/tools/cli/server"
)

type Environment struct {
	Home      string
	Platform  keystore.Platform
	Terminal  Terminal
	Connector server.Connector
}

func (Environment) Machine() Environment {
	const stty = "/bin/stty"
	home, _ := os.UserHomeDir()
	return Environment{
		Home:      home,
		Platform:  keystore.Platform{}.Current(),
		Terminal:  Terminal{Input: os.Stdin, Output: os.Stderr, Stty: stty},
		Connector: server.Connector{}.Patient(),
	}
}

func (environment Environment) Identity(address server.Address) Identity {
	return Identity{Client: environment.Connector.Connect(address, "")}
}
