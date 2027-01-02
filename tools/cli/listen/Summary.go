package listen

type Summary struct {
	ConversationID string `json:"conversationId"`
	LastMessageAt  string `json:"lastMessageAt"`
	LastChangeID   string `json:"lastChangeId"`
	ReadMessageID  string `json:"readMessageId"`
}
