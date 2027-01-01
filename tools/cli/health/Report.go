package health

import (
	"strings"

	"mesail.dev/tools/cli/command"
)

type Report struct {
	Server   string    `json:"server"`
	Services []Service `json:"services"`
}

func (report Report) Text() string {
	return strings.Join(report.lines(), "\n")
}

func (report Report) lines() []string {
	lines := []string{command.Plain{}.Text("server " + report.Server)}
	for _, each := range report.Services {
		lines = append(lines, command.Plain{}.Text(each.Service+"  "+each.Status))
	}
	return lines
}
