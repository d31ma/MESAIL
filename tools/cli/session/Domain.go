package session

type Domain struct {
	DomainID string `json:"domainId"`
	Admin    bool   `json:"admin"`
	Default  bool   `json:"default"`
}
