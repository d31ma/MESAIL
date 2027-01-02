package listen

import (
	"cmp"
	"net/http"
	"slices"
	"time"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/mail"
	"mesail.dev/tools/cli/server"
)

type CatchUp struct {
	Mailbox Mailbox
	Request command.Request
	Journal Journal
	Said    map[Change]string
}

func (catchUp CatchUp) Run() error {
	summaries, err := catchUp.summaries()
	if err != nil {
		return err
	}
	memory, err := catchUp.Journal.Load()
	if err != nil {
		return err
	}
	failure := catchUp.recovered(&memory, summaries)
	return cmp.Or(catchUp.Journal.Save(memory), failure)
}

func (catchUp CatchUp) summaries() ([]Summary, error) {
	call := server.Call{Method: http.MethodGet, Segments: []string{"messaging", "conversations"}}
	page, err := server.Listing[Summary]{Client: catchUp.Mailbox.Client, Call: call}.Read(server.Selection{All: true})
	return page.Items, err
}

func (catchUp CatchUp) recovered(memory *Memory, summaries []Summary) error {
	if !memory.Started {
		memory.Begin(summaries)
		return nil
	}
	return catchUp.missed(memory, summaries)
}

func (catchUp CatchUp) missed(memory *Memory, summaries []Summary) error {
	found, err := catchUp.synced(memory, memory.Changed(summaries))
	if err != nil {
		return err
	}
	if err := catchUp.reported(memory, found.Ordered()); err != nil {
		return err
	}
	memory.Advance(found.Cursors)
	return catchUp.reads(memory, summaries)
}

func (catchUp CatchUp) synced(memory *Memory, pending []SyncCursor) (Missed, error) {
	const mostCursors = 50
	found := Missed{Cursors: map[string]string{}}
	for len(pending) > 0 {
		size := min(len(pending), mostCursors)
		further, err := catchUp.batch(memory, &found, pending[:size])
		if err != nil {
			return Missed{}, err
		}
		pending = append(pending[size:], further...)
	}
	return found, nil
}

func (catchUp CatchUp) batch(memory *Memory, found *Missed, cursors []SyncCursor) ([]SyncCursor, error) {
	call := server.Call{Method: http.MethodPost, Segments: []string{"messaging", "sync"}, Body: SyncRequest{Cursors: cursors}}
	response := SyncResponse{}
	if err := catchUp.Mailbox.Client.Send(call, &response); err != nil {
		return nil, err
	}
	return catchUp.applied(memory, found, response.Conversations)
}

func (catchUp CatchUp) applied(memory *Memory, found *Missed, conversations []Synced) ([]SyncCursor, error) {
	further := []SyncCursor{}
	for _, conversation := range conversations {
		next, err := catchUp.conversation(memory, found, conversation)
		if err != nil {
			return nil, err
		}
		further = append(further, next...)
	}
	return further, nil
}

func (catchUp CatchUp) conversation(memory *Memory, found *Missed, synced Synced) ([]SyncCursor, error) {
	if synced.State == "gone" {
		memory.Forget(synced.ConversationID)
		return nil, nil
	}
	return catchUp.delivered(memory, found, synced)
}

func (catchUp CatchUp) delivered(memory *Memory, found *Missed, synced Synced) ([]SyncCursor, error) {
	messages, err := catchUp.current(synced)
	if err != nil {
		return nil, err
	}
	found.Keep(synced, messages)
	return memory.Further(synced), nil
}

func (catchUp CatchUp) current(synced Synced) ([]mail.Message, error) {
	if synced.State != "reset" {
		return synced.Messages, nil
	}
	return catchUp.reloaded(synced.ConversationID)
}

func (catchUp CatchUp) reloaded(conversation string) ([]mail.Message, error) {
	newest := server.Selection{Paging: server.Paging{Limit: "100"}}
	page, err := mail.Messaging{Client: catchUp.Mailbox.Client}.Messages(conversation, newest)
	slices.Reverse(page.Items)
	return page.Items, err
}

func (catchUp CatchUp) reported(memory *Memory, messages []mail.Message) error {
	for _, message := range messages {
		if err := catchUp.report(memory, message); err != nil {
			return err
		}
	}
	return nil
}

func (catchUp CatchUp) report(memory *Memory, message mail.Message) error {
	if !memory.Due(message) {
		return nil
	}
	change := Change{Type: memory.Kind(message), ConversationID: message.ConversationID, MessageID: message.MessageID}
	if err := catchUp.said(change, message); err != nil {
		return err
	}
	memory.Heard(change, message)
	return nil
}

func (catchUp CatchUp) reads(memory *Memory, summaries []Summary) error {
	for _, summary := range summaries {
		if err := catchUp.read(memory, summary); err != nil {
			return err
		}
	}
	return nil
}

func (catchUp CatchUp) read(memory *Memory, summary Summary) error {
	if !memory.Moved(summary) {
		return nil
	}
	change := Change{Type: "read.moved", ConversationID: summary.ConversationID, MessageID: summary.ReadMessageID}
	message, err := catchUp.Mailbox.Holds(change)
	if err != nil {
		return err
	}
	if err := catchUp.printed(change, message); err != nil {
		return err
	}
	memory.Heard(change, message)
	return nil
}

func (catchUp CatchUp) printed(change Change, message mail.Message) error {
	if message.Email == nil {
		return nil
	}
	return catchUp.said(change, message)
}

func (catchUp CatchUp) said(change Change, message mail.Message) error {
	catchUp.Said[change] = Memory{}.Stamp(message)
	return catchUp.Request.Print(Notice{}.Of(change, time.Now()))
}
