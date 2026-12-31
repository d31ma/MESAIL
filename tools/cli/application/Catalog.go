package application

import (
	"slices"

	"mesail.dev/tools/cli/about"
	"mesail.dev/tools/cli/adminread"
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/draft"
	"mesail.dev/tools/cli/files"
	"mesail.dev/tools/cli/find"
	"mesail.dev/tools/cli/mail"
	"mesail.dev/tools/cli/session"
)

type Catalog struct{}

func (Catalog) Commands() []command.Command {
	return about.Describe{}.With(slices.Concat(
		[]command.Command{about.Version{}.Command()},
		session.Commands{Environment: session.Environment{}.Machine()}.List(),
		mail.Commands{}.List(),
		find.Commands{}.List(),
		files.Commands{}.List(),
		draft.Commands{}.List(),
		adminread.Commands{}.List(),
	))
}
