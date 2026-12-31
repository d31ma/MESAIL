package server

import "mesail.dev/tools/cli/command"

type Selection struct {
	Paging Paging
	All    bool
}

func (selection Selection) Flags() []command.Flag {
	return append(Paging{}.Flags(), selection.everything())
}

func (selection Selection) Read(request command.Request) (Selection, error) {
	paging, err := Paging{}.Read(request.Flags)
	return Selection{Paging: paging, All: request.On(selection.everything().Name)}, err
}

func (Selection) everything() command.Flag {
	return command.Flag{Name: "all", Summary: "Read every page, at most 1000 items"}
}
