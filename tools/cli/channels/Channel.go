package channels

type Channel struct {
	ChannelID      string `json:"channelId"`
	Name           string `json:"name"`
	Topic          string `json:"topic,omitempty"`
	Visibility     string `json:"visibility"`
	EmailAddress   string `json:"emailAddress,omitempty"`
	Archived       bool   `json:"archived"`
	ConversationID string `json:"conversationId"`
}
