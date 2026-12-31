package session

import (
	"cmp"
	"errors"

	"mesail.dev/tools/cli/command"
)

type SignOut struct {
	Environment Environment
}

func (signOut SignOut) Command() command.Command {
	text := command.Types{}.Text()
	return command.Command{
		Name:      "signout",
		Summary:   "End the session and delete its kept key",
		Risk:      command.Risks{}.Session(),
		Arguments: []string{},
		Flags:     []command.Flag{},
		Output: []command.Field{
			{Name: "server", Type: text, Summary: "Address of the server"},
			{Name: "username", Type: text, Summary: "Name of the person who was signed in", Untrusted: true},
		},
		Run: signOut.answer,
	}
}

func (signOut SignOut) answer(request command.Request) (command.Answer, error) {
	lock, err := Lock{}.Held(signOut.Environment.Home)
	if err != nil {
		return command.Answer{}, err
	}
	defer lock.Release()
	held, err := Held{}.Open(signOut.Environment, request.Flags[command.GlobalFlags{}.Server().Name])
	if err != nil {
		return command.Answer{}, err
	}
	told := signOut.ended(held)
	return command.Answer{Data: Farewell{Server: held.Record.Server, Username: held.Record.Username}}, cmp.Or(held.Forget(), signOut.warned(told))
}

func (signOut SignOut) ended(held Held) error {
	return signOut.judged(held.judged(signOut.told(held)))
}

func (SignOut) told(held Held) error {
	key, err := held.Keys.Read(held.Record.Owner())
	if err != nil {
		return err
	}
	return held.Identity.End(key)
}

func (SignOut) judged(err error) error {
	failure := command.Failure{}
	if errors.As(err, &failure) && failure.Exit == (command.ExitCodes{}).NotSignedIn().Number {
		return nil
	}
	return err
}

func (SignOut) warned(err error) error {
	failure := command.Failure{}
	if errors.As(err, &failure) {
		failure.Message = "the key here was deleted, but the server was not told: " + failure.Message
		return failure
	}
	return err
}
