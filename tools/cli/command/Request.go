package command

type Request struct {
	Arguments []string
	Flags     map[string]string
	JSON      bool
}

func (request Request) On(flag string) bool {
	return request.Flags[flag] == "true"
}
