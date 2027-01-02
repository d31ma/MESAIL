package listen

import (
	"bufio"
	"cmp"
	"io"
	"net/http"
	"net/url"
	"time"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/mail"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type Connection struct {
	Environment session.Environment
	Request     command.Request
	Said        map[Change]string
}

func (connection Connection) Follow() (bool, error) {
	client, err := session.Access{Environment: connection.Environment}.Open(connection.Request)
	if err != nil {
		return false, err
	}
	stream, err := connection.stream(client)
	if err != nil {
		return false, err
	}
	defer stream.Close()
	mailbox := Mailbox{Client: client}
	connection.Said = map[Change]string{}
	if err := connection.recovered(mailbox); err != nil {
		return false, err
	}
	return true, connection.followed(mailbox, bufio.NewScanner(stream))
}

func (connection Connection) recovered(mailbox Mailbox) error {
	return mailbox.judged(CatchUp{Mailbox: mailbox, Request: connection.Request, Journal: connection.journal(), Said: connection.Said}.Run())
}

func (connection Connection) journal() Journal {
	return Journal{Home: connection.Environment.Home}
}

func (connection Connection) stream(client server.Client) (io.ReadCloser, error) {
	ticket := Ticket{}
	if err := client.Send(connection.call(http.MethodPost, "tickets"), &ticket); err != nil {
		return nil, err
	}
	call := connection.call(http.MethodGet, "stream")
	call.Query = url.Values{"ticket": {ticket.Ticket}}
	return client.Stream(call, connection.longest())
}

func (Connection) call(method string, further string) server.Call {
	return server.Call{Method: method, Segments: []string{"realtime", further}}
}

func (Connection) longest() time.Duration {
	const longest = 5 * time.Minute
	return longest
}

func (connection Connection) followed(mailbox Mailbox, lines *bufio.Scanner) error {
	change := Change{}
	var failure error
	for failure == nil && !change.Last() && lines.Scan() {
		change = Change{}.Read(lines.Text())
		failure = connection.announced(mailbox, change)
	}
	return cmp.Or(failure, change.Ended())
}

func (connection Connection) announced(mailbox Mailbox, change Change) error {
	message, err := mailbox.Holds(change)
	if err != nil {
		return err
	}
	return connection.printed(message, change)
}

func (connection Connection) printed(message mail.Message, change Change) error {
	if message.Email == nil || connection.echo(message, change) {
		return nil
	}
	if err := connection.Request.Print(Notice{}.Of(change, time.Now())); err != nil {
		return err
	}
	return connection.remembered(message, change)
}

func (connection Connection) echo(message mail.Message, change Change) bool {
	stamp, said := connection.Said[change]
	delete(connection.Said, change)
	return said && stamp == Memory{}.Stamp(message)
}

func (connection Connection) remembered(message mail.Message, change Change) error {
	memory, err := connection.journal().Load()
	if err != nil {
		return err
	}
	memory.Heard(change, message)
	return connection.journal().Save(memory)
}
