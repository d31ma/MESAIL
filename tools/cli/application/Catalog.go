package application

import (
	"slices"

	"mesail.dev/tools/cli/about"
	"mesail.dev/tools/cli/adminread"
	"mesail.dev/tools/cli/channels"
	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/draft"
	"mesail.dev/tools/cli/files"
	"mesail.dev/tools/cli/health"
	"mesail.dev/tools/cli/listen"
	"mesail.dev/tools/cli/mail"
	"mesail.dev/tools/cli/people"
	"mesail.dev/tools/cli/search"
	"mesail.dev/tools/cli/session"
)

type Catalog struct{}

func (Catalog) Commands() []command.Command {
	environment := session.Environment{}.Machine()
	return about.Describe{}.With(slices.Concat(
		[]command.Command{about.Version{}.Command()},
		session.Commands{Environment: environment}.List(),
		mail.Commands{Environment: environment}.List(),
		search.Commands{Environment: environment}.List(),
		people.Commands{Environment: environment}.List(),
		channels.Commands{Environment: environment}.List(),
		health.Commands{Environment: environment}.List(),
		files.Commands{Environment: environment}.List(),
		draft.Commands{Environment: environment}.List(),
		listen.Commands{Environment: environment}.List(),
		adminread.Commands{Environment: environment}.List(),
	))
}
