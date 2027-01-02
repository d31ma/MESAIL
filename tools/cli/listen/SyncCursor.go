package listen

type SyncCursor struct {
	ConversationID string `json:"conversationId"`
	After          string `json:"after"`
}
