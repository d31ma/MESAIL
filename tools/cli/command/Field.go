package command

type Field struct {
	Name      string `json:"name"`
	Type      string `json:"type"`
	Summary   string `json:"summary"`
	Untrusted bool   `json:"untrusted"`
}
