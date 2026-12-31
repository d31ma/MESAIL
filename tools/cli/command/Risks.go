package command

type Risks struct{}

func (Risks) Read() Risk {
	return "read"
}
