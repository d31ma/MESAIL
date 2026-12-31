package session

import (
	"errors"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/keystore"
	"mesail.dev/tools/cli/server"
)

type SignIn struct {
	Environment Environment
}

func (signIn SignIn) Command() command.Command {
	return command.Command{
		Name:      "signin",
		Summary:   "Sign in, a person types the password",
		Risk:      command.Risks{}.Session(),
		Arguments: []string{},
		Flags:     []command.Flag{{Name: signIn.keepFlag(), Summary: "Stay signed in for up to 90 days"}},
		Output:    Report{}.Fields(),
		Run:       signIn.answer,
	}
}

func (signIn SignIn) answer(request command.Request) (command.Answer, error) {
	lock, err := Lock{}.Held(signIn.Environment.Home)
	if err != nil {
		return command.Answer{}, err
	}
	defer lock.Release()
	ready, err := signIn.prepared(request)
	if err != nil {
		return command.Answer{}, err
	}
	report, err := signIn.entered(ready, request.Flags[signIn.keepFlag()] != "")
	return command.Answer{Data: report}, err
}

func (SignIn) keepFlag() string {
	return "keep"
}

func (signIn SignIn) prepared(request command.Request) (Held, error) {
	file := RecordFile{}.At(signIn.Environment.Home)
	if err := file.Absent(); err != nil {
		return Held{}, err
	}
	keys, err := signIn.Environment.Platform.Store()
	if err != nil {
		return Held{}, err
	}
	address, err := signIn.address(request.Flags[command.GlobalFlags{}.Server().Name])
	if err != nil {
		return Held{}, err
	}
	return signIn.asking(request, file, keys, address)
}

func (signIn SignIn) address(flag string) (server.Address, error) {
	settings, err := server.SettingsFile{}.At(signIn.Environment.Home).Read()
	if err != nil {
		return server.Address{}, err
	}
	return server.Address{}.Read(settings.Overridden(flag).Server)
}

func (signIn SignIn) asking(request command.Request, file RecordFile, keys keystore.Store, address server.Address) (Held, error) {
	held := Held{Record: Record{Server: address.Text()}, File: file, Keys: keys, Identity: signIn.Environment.Identity(address)}
	return held, signIn.person(request.JSON)
}

func (signIn SignIn) person(program bool) error {
	if program {
		return command.ExitCodes{}.NeedsYes().Failure("signin asks for a password, run it in a terminal without --json")
	}
	return signIn.Environment.Terminal.Check()
}

func (signIn SignIn) entered(held Held, keep bool) (Report, error) {
	typed, err := signIn.typed(keep)
	if err != nil {
		return Report{}, err
	}
	granted, err := held.Identity.SignIn(typed)
	if err != nil {
		return Report{}, signIn.explained(err)
	}
	held.Record = Record{Server: held.Record.Server, Username: granted.Me.Username, Kept: keep}
	return Report{}.Of(held.Record, granted), signIn.kept(held, granted.SessionKey)
}

func (signIn SignIn) typed(keep bool) (SignInRequest, error) {
	terminal := signIn.Environment.Terminal
	login, err := terminal.Line("Login: ")
	if err != nil {
		return SignInRequest{}, err
	}
	password, err := terminal.Hidden("Password: ")
	if err != nil {
		return SignInRequest{}, err
	}
	code, err := terminal.Hidden("2-step code (press Enter if you have none): ")
	return SignInRequest{Login: login, Password: password, OneTimeCode: code, KeepSignedIn: keep}, err
}

func (signIn SignIn) explained(err error) error {
	failure := command.Failure{}
	if errors.As(err, &failure) && failure.Exit == (command.ExitCodes{}).NotSignedIn().Number {
		failure.Message = "the sign-in was refused, check the login, password and 2-step code"
		return failure
	}
	return err
}

func (signIn SignIn) kept(held Held, key string) error {
	err := signIn.stored(held, key)
	if err != nil {
		return errors.Join(err, held.Identity.End(key), held.Forget())
	}
	return nil
}

func (SignIn) stored(held Held, key string) error {
	if err := held.Keys.Save(held.Record.Owner(), key); err != nil {
		return err
	}
	return held.File.Write(held.Record)
}
