package session

type DomainRequest struct {
	SessionKey string `json:"sessionKey"`
	DomainID   string `json:"domainId"`
}
