package mail

type Message struct {
	MessageID      string       `json:"messageId"`
	ConversationID string       `json:"conversationId"`
	ThreadRootID   string       `json:"threadRootId"`
	Author         Author       `json:"author"`
	Body           string       `json:"body"`
	BodyFormat     string       `json:"bodyFormat"`
	Truncated      bool         `json:"truncated"`
	Attachments    []Attachment `json:"attachments"`
	Email          *Email       `json:"email"`
	ReplyCount     int          `json:"replyCount"`
	EditedAt       string       `json:"editedAt"`
	DeletedAt      string       `json:"deletedAt"`
	CreatedAt      string       `json:"createdAt"`
}
