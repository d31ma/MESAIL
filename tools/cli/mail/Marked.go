package mail

import "mesail.dev/tools/cli/command"

type Marked struct {
	ConversationID string `json:"conversationId"`
	MessageID      string `json:"messageId"`
}

func (marked Marked) Text() string {
	return command.Plain{}.Text("read up to " + marked.MessageID + " in " + marked.ConversationID)
}
