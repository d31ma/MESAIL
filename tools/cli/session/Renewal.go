package session

import "mesail.dev/tools/cli/command"

type Renewal struct {
	Environment Environment
}

func (renewal Renewal) Run(request command.Request, renew func(Held, string) (Granted, error)) (Report, error) {
	lock, err := Lock{}.Held(renewal.Environment.Home)
	if err != nil {
		return Report{}, err
	}
	defer lock.Release()
	held, err := Held{}.Open(renewal.Environment, request.Flags[command.GlobalFlags{}.Server().Name])
	if err != nil {
		return Report{}, err
	}
	granted, err := held.Renewed(func(key string) (Granted, error) { return renew(held, key) })
	return Report{}.Of(held.Record, granted), err
}
