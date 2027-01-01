package command

type Following struct {
	Cursor string
}

func (following Following) Lines() []string {
	return following.line()
}

func (following Following) line() []string {
	if following.Cursor == "" {
		return nil
	}
	return []string{"next: --cursor " + Plain{}.Text(following.Cursor)}
}
