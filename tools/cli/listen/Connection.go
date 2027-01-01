package listen

import (
	"bufio"
	"cmp"
	"io"
	"net/http"
	"net/url"
	"time"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/server"
	"mesail.dev/tools/cli/session"
)

type Connection struct {
	Environment session.Environment
	Request     command.Request
}

func (connection Connection) Follow() error {
	client, err := session.Access{Environment: connection.Environment}.Open(connection.Request)
	if err != nil {
		return err
	}
	stream, err := connection.stream(client)
	if err != nil {
		return err
	}
	defer stream.Close()
	return connection.followed(Mailbox{Client: client}, bufio.NewScanner(stream))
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
	email, err := mailbox.Holds(change)
	if err != nil {
		return err
	}
	return connection.printed(email, change)
}

func (connection Connection) printed(email bool, change Change) error {
	if !email {
		return nil
	}
	return connection.Request.Print(Notice{}.Of(change, time.Now()))
}
