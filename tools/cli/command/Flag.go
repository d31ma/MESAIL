package command

type Flag struct {
	Name       string `json:"name"`
	Summary    string `json:"summary"`
	TakesValue bool   `json:"takesValue"`
}
