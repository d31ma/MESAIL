package session

type DomainLine struct {
	Domain
	Active bool `json:"active"`
}
