package session

import "mesail.dev/tools/cli/command"

type Farewell struct {
	Server   string `json:"server"`
	Username string `json:"username"`
}

func (farewell Farewell) Text() string {
	return command.Plain{}.Text("signed out " + farewell.Username + " at " + farewell.Server)
}
