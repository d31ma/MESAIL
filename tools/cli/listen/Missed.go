package listen

import (
	"slices"

	"mesail.dev/tools/cli/mail"
)

type Missed struct {
	Messages []mail.Message
	Cursors  map[string]string
}

func (missed *Missed) Keep(synced Synced, messages []mail.Message) {
	missed.Messages = append(missed.Messages, messages...)
	missed.Cursors[synced.ConversationID] = synced.Next
}

func (missed Missed) Ordered() []mail.Message {
	slices.SortStableFunc(missed.Messages, missed.compared)
	return missed.Messages
}

func (Missed) compared(first mail.Message, second mail.Message) int {
	memory := Memory{}
	return memory.compared(memory.Stamp(first), memory.Stamp(second))
}
