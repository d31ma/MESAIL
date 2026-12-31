package command

type Risks struct{}

func (Risks) Read() Risk {
	return "read"
}

func (Risks) Session() Risk {
	return "session"
}

func (Risks) Mark() Risk {
	return "mark"
}
