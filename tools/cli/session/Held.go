package session

import (
	"cmp"
	"errors"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/keystore"
	"mesail.dev/tools/cli/server"
)

type Held struct {
	Record   Record
	File     RecordFile
	Keys     keystore.Store
	Identity Identity
}

func (Held) Open(environment Environment, flag string) (Held, error) {
	file := RecordFile{}.At(environment.Home)
	record, err := file.Read()
	if err != nil {
		return Held{}, err
	}
	address, err := Held{Record: record}.address(flag)
	if err != nil {
		return Held{}, err
	}
	routed, err := Target{Environment: environment}.Routed(address)
	if err != nil {
		return Held{}, err
	}
	keys, err := environment.Platform.Store()
	return Held{Record: record, File: file, Keys: keys, Identity: environment.Identity(routed)}, err
}

func (held Held) address(flag string) (server.Address, error) {
	kept, err := server.Address{}.Read(held.Record.Server)
	if err != nil {
		return server.Address{}, err
	}
	return held.matched(kept, flag)
}

func (held Held) matched(kept server.Address, flag string) (server.Address, error) {
	if flag == "" {
		return kept, nil
	}
	return held.same(kept, flag)
}

func (held Held) same(kept server.Address, flag string) (server.Address, error) {
	asked, err := server.Address{}.Read(flag)
	if err != nil {
		return server.Address{}, err
	}
	return kept, held.equal(asked.Text(), kept.Text())
}

func (Held) equal(asked string, kept string) error {
	if asked != kept {
		return command.ExitCodes{}.NotSignedIn().Failure("not signed in to that server")
	}
	return nil
}

func (held Held) Renewed(renew func(key string) (Granted, error)) (Granted, error) {
	key, err := held.Keys.Read(held.Record.Owner())
	if err != nil {
		return Granted{}, err
	}
	granted, err := renew(key)
	if err != nil {
		return Granted{}, held.judged(err)
	}
	return granted, held.Keys.Save(held.Record.Owner(), granted.SessionKey)
}

func (held Held) Refreshed(key string) (Granted, error) {
	return held.Identity.Refresh(key)
}

func (held Held) Forget() error {
	return errors.Join(held.Keys.Delete(held.Record.Owner()), held.File.Remove())
}

func (Held) Ended(failure command.Failure) bool {
	return failure.Code == "access_revoked"
}

func (held Held) judged(err error) error {
	failure := command.Failure{}
	if errors.As(err, &failure) && held.Ended(failure) {
		return held.revoked(failure)
	}
	return err
}

func (held Held) revoked(failure command.Failure) error {
	failure.Exit = command.ExitCodes{}.NotSignedIn().Number
	return cmp.Or(held.Forget(), error(failure))
}
