package about

import (
	"strings"

	"mesail.dev/tools/cli/command"
)

type Description struct {
	Commands    []command.Command  `json:"commands"`
	GlobalFlags []command.Flag     `json:"globalFlags"`
	ExitCodes   []command.ExitCode `json:"exitCodes"`
}

func (description Description) Text() string {
	return strings.Join(description.lines(), "\n")
}

func (description Description) lines() []string {
	lines := []string{}
	for _, each := range description.Commands {
		lines = append(lines, each.Name+": "+each.Summary)
	}
	return lines
}
