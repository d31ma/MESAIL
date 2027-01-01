package session

import (
	"cmp"

	"mesail.dev/tools/cli/server"
)

type Target struct {
	Environment Environment
}

func (target Target) Configured(flag string) (server.Address, error) {
	settings, err := server.SettingsFile{}.At(target.Environment.Home).Read()
	if err != nil {
		return server.Address{}, err
	}
	return server.Address{}.Read(settings.Overridden(flag).Server)
}

func (target Target) Reachable(flag string) (server.Address, error) {
	record, _ := RecordFile{}.At(target.Environment.Home).Read()
	return target.Configured(cmp.Or(flag, record.Server))
}
