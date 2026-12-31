package command

type Types struct{}

func (Types) Text() string {
	return "string"
}

func (Types) List() string {
	return "array"
}

func (Types) Truth() string {
	return "boolean"
}
