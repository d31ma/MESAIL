package listen

import (
	"cmp"
	"time"

	"mesail.dev/tools/cli/command"
	"mesail.dev/tools/cli/session"
)

type Commands struct {
	Environment session.Environment
	Spacing     time.Duration
}

func (commands Commands) List() []command.Command {
	return []command.Command{
		Listen{Environment: commands.Environment, Spacing: cmp.Or(commands.Spacing, commands.Calm())}.Command(),
	}
}

func (Commands) Calm() time.Duration {
	const spacing = 10 * time.Second
	return spacing
}
