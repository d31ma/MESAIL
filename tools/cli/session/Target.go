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
	address, err := server.Address{}.Read(settings.Overridden(flag).Server)
	if err != nil {
		return server.Address{}, err
	}
	return address.Through(settings.Proxy)
}

func (target Target) Routed(address server.Address) (server.Address, error) {
	settings, err := server.SettingsFile{}.At(target.Environment.Home).Read()
	if err != nil {
		return server.Address{}, err
	}
	return address.Through(settings.Proxy)
}

func (target Target) Reachable(flag string) (server.Address, error) {
	record, _ := RecordFile{}.At(target.Environment.Home).Read()
	return target.Configured(cmp.Or(flag, record.Server))
}
