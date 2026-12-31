package session

type Member struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	DomainID    string `json:"domainId"`
}
