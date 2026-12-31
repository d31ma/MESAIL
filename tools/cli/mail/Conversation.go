package mail

type Conversation struct {
	ConversationID string `json:"conversationId"`
	Kind           string `json:"kind"`
	Title          string `json:"title"`
	HasExternal    bool   `json:"hasExternal"`
	UnreadCount    int    `json:"unreadCount"`
	MentionCount   int    `json:"mentionCount"`
	LastMessageAt  string `json:"lastMessageAt"`
	ReadMessageID  string `json:"readMessageId"`
}
