package command

type Following struct {
	Cursor string
}

func (following Following) Lines() []string {
	if following.Cursor == "" {
		return nil
	}
	return []string{"next: --cursor " + Plain{}.Text(following.Cursor)}
}
