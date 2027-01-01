package command

type Risks struct{}

func (Risks) Read() Risk {
	return "read"
}

func (Risks) Session() Risk {
	return "session"
}

func (Risks) File() Risk {
	return "file"
}

func (Risks) Mark() Risk {
	return "mark"
}
