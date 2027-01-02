package listen

import "mesail.dev/tools/cli/mail"

type Synced struct {
	ConversationID string         `json:"conversationId"`
	State          string         `json:"state"`
	Messages       []mail.Message `json:"messages"`
	Next           string         `json:"next"`
	More           bool           `json:"more"`
}
