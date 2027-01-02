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
	Patience    Patience
}

func (commands Commands) List() []command.Command {
	return []command.Command{
		Listen{Environment: commands.Environment, Spacing: cmp.Or(commands.Spacing, commands.Calm()), Patience: cmp.Or(commands.Patience, commands.Steady())}.Command(),
	}
}

func (Commands) Calm() time.Duration {
	const spacing = 10 * time.Second
	return spacing
}

func (commands Commands) Steady() Patience {
	const longest, limit = time.Minute, 10 * time.Minute
	return Patience{First: commands.Calm(), Longest: longest, Limit: limit}
}
