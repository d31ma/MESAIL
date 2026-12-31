package server

import "cmp"

type Settings struct {
	Server string `json:"server"`
	Output string `json:"output"`
}

func (settings Settings) Overridden(server string) Settings {
	return Settings{Server: cmp.Or(server, settings.Server), Output: settings.Output}
}
