package people

type Recipient struct {
	Address           string   `json:"address"`
	DisplayName       string   `json:"displayName"`
	Kind              string   `json:"kind"`
	MemberID          string   `json:"memberId,omitempty"`
	ChannelID         string   `json:"channelId,omitempty"`
	DefaultDelivery   string   `json:"defaultDelivery"`
	AllowedDeliveries []string `json:"allowedDeliveries"`
}
