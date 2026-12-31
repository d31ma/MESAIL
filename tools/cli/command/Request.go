package command

type Request struct {
	Arguments []string
	Flags     map[string]string
	JSON      bool
}
