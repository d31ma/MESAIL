package people

type Member struct {
	MemberID       string `json:"memberId,omitempty"`
	DisplayName    string `json:"displayName"`
	PrimaryAddress string `json:"primaryAddress"`
}
