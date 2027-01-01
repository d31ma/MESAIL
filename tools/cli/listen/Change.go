package listen

import (
	"encoding/json"
	"slices"
	"strings"

	"mesail.dev/tools/cli/command"
)

type Change struct {
	Type           string `json:"type"`
	ConversationID string `json:"conversationId"`
	MessageID      string `json:"messageId"`
	Code           int    `json:"code"`
}

func (Change) Read(line string) Change {
	change := Change{}
	data, _ := strings.CutPrefix(line, "data: ")
	_ = json.Unmarshal([]byte(data), &change)
	return change
}

func (change Change) OfAMessage() bool {
	return change.MessageID != "" && slices.Contains(change.messageTypes(), change.Type)
}

func (change Change) Last() bool {
	return change.Code != 0
}

func (change Change) Ended() error {
	return change.judged()
}

func (Change) messageTypes() []string {
	return []string{"message.created", "message.edited", "message.deleted", "read.moved"}
}

func (change Change) judged() error {
	const tokenEnded = 4401
	if change.Code != tokenEnded {
		return command.ExitCodes{}.Unavailable().Failure("the live stream ended")
	}
	return nil
}
