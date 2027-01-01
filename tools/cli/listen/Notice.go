package listen

import (
	"fmt"
	"time"

	"mesail.dev/tools/cli/command"
)

type Notice struct {
	Type           string `json:"type"`
	ConversationID string `json:"conversationId"`
	MessageID      string `json:"messageId"`
	Time           string `json:"time"`
}

func (Notice) Of(change Change, heard time.Time) Notice {
	return Notice{Type: change.Type, ConversationID: change.ConversationID, MessageID: change.MessageID, Time: heard.UTC().Format(time.RFC3339)}
}

func (notice Notice) Text() string {
	return command.Plain{}.Text(fmt.Sprintf("%s  %s  %s  %s", notice.Time, notice.Type, notice.ConversationID, notice.MessageID))
}
