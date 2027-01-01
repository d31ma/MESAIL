package listen

import (
	"errors"
	"slices"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/mail"
	"mesail.dev/tools/cli/server"
)

type Mailbox struct {
	Client server.Client
}

func (mailbox Mailbox) Holds(change Change) (bool, error) {
	message, err := mailbox.message(change)
	return message.Email != nil, mailbox.judged(err)
}

func (mailbox Mailbox) message(change Change) (mail.Message, error) {
	if !change.OfAMessage() {
		return mail.Message{}, nil
	}
	return mail.Messaging{Client: mailbox.Client}.Message(change.MessageID)
}

func (mailbox Mailbox) judged(err error) error {
	failure := command.Failure{}
	if errors.As(err, &failure) && mailbox.passing(failure) {
		return nil
	}
	return err
}

func (Mailbox) passing(failure command.Failure) bool {
	exits := command.ExitCodes{}
	return slices.Contains([]int{exits.NotFound().Number, exits.NotSignedIn().Number}, failure.Exit)
}
