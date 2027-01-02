package listen

import (
	"time"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type Listen struct {
	Environment session.Environment
	Spacing     time.Duration
	Patience    Patience
}

func (listen Listen) Command() command.Command {
	return command.Command{
		Name:      "listen",
		Summary:   "Print one line for each change to your email until stopped; you can look active meanwhile",
		Risk:      command.Risks{}.Read(),
		Arguments: []string{},
		Flags:     []command.Flag{},
		Output: []command.Field{
			{Name: "type", Type: command.Types{}.Text(), Summary: "message.created, message.edited, message.deleted or read.moved"},
			{Name: "conversationId", Type: command.Types{}.Text(), Summary: "The conversation"},
			{Name: "messageId", Type: command.Types{}.Text(), Summary: "The message"},
			{Name: "time", Type: command.Types{}.Text(), Summary: "When this tool heard of the change, in UTC"},
		},
		Run: listen.answer,
	}
}

func (listen Listen) answer(request command.Request) (command.Answer, error) {
	return command.Answer{}, listen.repeated(Connection{Environment: listen.Environment, Request: request})
}

func (listen Listen) repeated(connection Connection) error {
	pace := time.NewTicker(listen.Spacing)
	defer pace.Stop()
	absence, failure := listen.attempt(connection, Absence{Patience: listen.Patience})
	for absence.bearable(failure) {
		absence.rest(pace.C)
		absence, failure = listen.attempt(connection, absence)
	}
	return failure
}

func (listen Listen) attempt(connection Connection, absence Absence) (Absence, error) {
	opened, failure := connection.Follow()
	return absence.after(opened, failure), failure
}
