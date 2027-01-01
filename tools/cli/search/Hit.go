package search

type Hit struct {
	MessageID      string `json:"messageId"`
	ConversationID string `json:"conversationId"`
	Snippet        string `json:"snippet"`
	CreatedAt      string `json:"createdAt"`
}
